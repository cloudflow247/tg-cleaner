package tg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

// ErrNotAuthorized is returned by WithClient when authentication is required but
// no valid session exists.
var ErrNotAuthorized = errors.New("not authorized — run `tg-cleaner auth` first")

// Config holds the Telegram application credentials from the environment.
type Config struct {
	AppID   int
	AppHash string
}

// LoadConfig reads TG_API_ID and TG_API_HASH, returning a friendly error if
// either is missing or malformed.
func LoadConfig() (Config, error) {
	idStr := os.Getenv("TG_API_ID")
	hash := os.Getenv("TG_API_HASH")
	if idStr == "" || hash == "" {
		return Config{}, errors.New("TG_API_ID and TG_API_HASH must be set — obtain them from https://my.telegram.org")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return Config{}, fmt.Errorf("TG_API_ID must be an integer: %w", err)
	}
	return Config{AppID: id, AppHash: hash}, nil
}

// newClient builds a gotd client backed by the encrypted session storage.
func newClient() (*telegram.Client, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	storage, err := DefaultStorage()
	if err != nil {
		return nil, err
	}
	return telegram.NewClient(cfg.AppID, cfg.AppHash, telegram.Options{
		SessionStorage: storage,
		// Transparently wait out Telegram's FLOOD_WAIT rate limits on every RPC
		// (dialog fetch as well as actions) instead of erroring out.
		Middlewares: []telegram.Middleware{
			floodWaitWaiter(notifyFloodWait),
		},
	}), nil
}

// WithClient connects to Telegram and runs fn with the live API. Everything that
// needs the network must happen inside fn, because gotd owns the connection only
// for the duration of the callback. When requireAuth is true and no valid
// session exists, it returns ErrNotAuthorized without calling fn.
func WithClient(ctx context.Context, requireAuth bool, fn func(ctx context.Context, api *tg.Client) error) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	return client.Run(ctx, func(ctx context.Context) error {
		if requireAuth {
			status, err := client.Auth().Status(ctx)
			if err != nil {
				return fmt.Errorf("check auth status: %w", err)
			}
			if !status.Authorized {
				return ErrNotAuthorized
			}
		}
		return fn(ctx, client.API())
	})
}
