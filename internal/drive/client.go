package drive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

var oauth2SecretKeys = []string{"type", "client_id", "client_secret", "token"}

type Client struct {
	svc *drive.Service
}

func validateOAuthSecrets(secrets map[string]string) error {
	var err error
	for _, k := range oauth2SecretKeys {
		v, ok := secrets[k]
		if !ok || v == "" {
			err = errors.Join(err, fmt.Errorf("missing required field: %s", k))
		}
	}

	return err
}

func oauth2Credentials(ctx context.Context, secrets map[string]string) (oauth2.TokenSource, error) {
	err := validateOAuthSecrets(secrets)
	if err != nil {
		return nil, fmt.Errorf("invalid oauth2 secret: %w", err)
	}
	config := oauth2.Config{
		ClientID:     secrets["client_id"],
		ClientSecret: secrets["client_secret"],
		Endpoint:     google.Endpoint,
	}

	var token oauth2.Token
	err = json.Unmarshal([]byte(secrets["token"]), &token)
	if err != nil {
		return nil, fmt.Errorf("failed to parse secret token: %w", err)
	}
	tokenSrc := config.TokenSource(ctx, &token)
	return tokenSrc, nil
}

func NewClient(ctx context.Context, secrets map[string]string) (*Client, error) {
	secretType, ok := secrets["type"]
	if ok && secretType != "oauth" {
		return nil, fmt.Errorf("invalid type: %s", secretType)
	}
	tokenSrc, err := oauth2Credentials(ctx, secrets)
	if err != nil {
		return nil, err
	}
	svc, err := drive.NewService(ctx, option.WithTokenSource(tokenSrc))
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Drive API service: %w", err)
	}

	return &Client{svc: svc}, nil
}

var escapeReplacer = strings.NewReplacer("\\", "\\\\", "'", "\\'")

func escape(s string) string {
	return escapeReplacer.Replace(s)
}

func (c Client) EnsureFolder(ctx context.Context, parent string, name string) (string, error) {
	r, err := c.svc.Files.List().
		Q(
			fmt.Sprintf(
				"'%s' in parents and name = '%s' and trashed = false and mimeType = 'application/vnd.google-apps.folder'",
				escapeReplacer.Replace(parent),
				escapeReplacer.Replace(name),
			),
		).
		Context(ctx).
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to list folders in %s: %w", parent, err)
	}
	if len(r.Files) != 0 {
		return r.Files[0].Id, nil
	}
	file := &drive.File{
		MimeType: "application/vnd.google-apps.folder",
		Name:     name,
		Parents:  []string{parent},
	}
	f, err := c.svc.Files.Create(file).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("failed to create folder %q in %s: %w", name, parent, err)
	}
	return f.Id, nil
}

func (c Client) TrashFolder(ctx context.Context, id string) error {
	_, err := c.svc.Files.Update(id, &drive.File{Trashed: true}).
		Context(ctx).
		Do()
	if err != nil {
		var res *googleapi.Error
		ok := errors.As(err, &res)
		if ok && res.Code == 404 {
			return nil
		}
		return fmt.Errorf("failed to trash folder %s: %w", id, err)
	}

	return nil
}
