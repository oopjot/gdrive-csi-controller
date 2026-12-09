package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	driver "github.com/oopjot/gdrive-csi-controller/internal/driver"
)

func main() {
	endpoint := flag.String("endpoint", "", "Socket endpoint url.")
	mode := flag.String("mode", "", "Plugin mode. Supports controller and node")
	nodeID := flag.String("node-id", "", "Node id when ran in node mode.")
	flag.Parse()
	cfg := driver.Config{
		Endpoint: *endpoint,
		Mode:     driver.Mode(*mode),
		NodeID:   *nodeID,
	}
	err := cfg.Validate()
	if err != nil {
		log.Fatalf("invalid config: %s", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()
	s := driver.NewServer(cfg)
	err = s.Run(ctx)
	if err != nil {
		log.Printf("failed to run GRPC server: %s\n", err)
		log.Println("exiting...")
		os.Exit(1)
	}
}
