package tg

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"golang.org/x/term"
)

// termAuth drives the interactive login: phone → code → optional 2FA password.
type termAuth struct{}

var _ auth.UserAuthenticator = termAuth{}

func (termAuth) Phone(_ context.Context) (string, error) {
	fmt.Print("Phone number (with country code, e.g. +15551234567): ")
	return readLine()
}

func (termAuth) Code(_ context.Context, _ *tg.AuthSentCode) (string, error) {
	fmt.Print("Login code (sent via Telegram): ")
	return readLine()
}

func (termAuth) Password(_ context.Context) (string, error) {
	fmt.Print("2FA password: ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func (termAuth) SignUp(_ context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("this Telegram account does not exist; tg-cleaner does not create accounts")
}

func (termAuth) AcceptTermsOfService(_ context.Context, _ tg.HelpTermsOfService) error {
	return nil
}

func readLine() (string, error) {
	s := bufio.NewScanner(os.Stdin)
	if !s.Scan() {
		if err := s.Err(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("no input")
	}
	return strings.TrimSpace(s.Text()), nil
}

// Login authenticates interactively if no valid session exists and persists the
// session for future runs.
func Login(ctx context.Context) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	return client.Run(ctx, func(ctx context.Context) error {
		flow := auth.NewFlow(termAuth{}, auth.SendCodeOptions{})
		if err := client.Auth().IfNecessary(ctx, flow); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
		self, err := client.Self(ctx)
		if err != nil {
			return err
		}
		name := strings.TrimSpace(self.FirstName + " " + self.LastName)
		fmt.Printf("✓ Logged in as %s (id %d). Session saved.\n", name, self.ID)
		return nil
	})
}
