package driver

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Server struct {
	cfg     Config
	grpcSrv *grpc.Server
}

func socketURL(endpointURL string) (string, error) {
	u, err := url.Parse(endpointURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "unix" {
		return "", errors.New("only unix:// scheme is accepted")
	}
	return u.Path, nil
}

func logInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	elapsed := time.Since(start)
	log.Printf("%s %s %s", info.FullMethod, status.Code(err), elapsed)
	return resp, err
}

func NewServer(cfg Config) Server {
	opts := []grpc.ServerOption{
		grpc.UnaryInterceptor(logInterceptor),
	}
	s := grpc.NewServer(opts...)

	identity := IdentityServer{mode: cfg.Mode}
	csi.RegisterIdentityServer(s, identity)
	reflection.Register(s)

	return Server{
		cfg:     cfg,
		grpcSrv: s,
	}
}

func (s Server) Run(ctx context.Context) error {
	address, err := socketURL(s.cfg.Endpoint)
	if err != nil {
		return fmt.Errorf("failed to parse endpoint URL: %w", err)
	}
	err = os.Remove(address)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to remove stale socket: %w", err)
	}

	lis, err := net.Listen("unix", address)
	if err != nil {
		return fmt.Errorf("failed to create listener: %w", err)
	}
	defer os.Remove(address)

	go func() {
		<-ctx.Done()
		log.Printf("GRPC server shutting down. Reason: %s", context.Cause(ctx))
		s.grpcSrv.GracefulStop()
	}()

	err = s.grpcSrv.Serve(lis)
	if err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}
	return nil
}
