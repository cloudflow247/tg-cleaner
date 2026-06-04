package tg

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gotd/td/session"
	"github.com/zalando/go-keyring"
)

// Keyring stores strings; the AES key is binary, so it is base64-encoded there.
func encodeKey(key []byte) string { return base64.StdEncoding.EncodeToString(key) }

func decodeKey(s string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	if len(key) != keySize {
		return nil, errors.New("unexpected key size")
	}
	return key, nil
}

const (
	keyringService = "tg-cleaner"
	keyringUser    = "session-key"
	keySize        = 32 // AES-256
)

// EncryptedStorage implements gotd's session.Storage, persisting the session
// blob to disk encrypted with AES-256-GCM. It is the on-disk format; the key is
// managed separately (OS keyring, with a file fallback).
type EncryptedStorage struct {
	Path string
	Key  []byte
}

var _ session.Storage = (*EncryptedStorage)(nil)

// LoadSession reads and decrypts the session file. Returns session.ErrNotFound
// when no session has been stored yet, which is how gotd detects a fresh login.
func (s *EncryptedStorage) LoadSession(_ context.Context) ([]byte, error) {
	raw, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}
	plain, err := decrypt(s.Key, raw)
	if err != nil {
		return nil, fmt.Errorf("decrypt session (corrupt or wrong key): %w", err)
	}
	return plain, nil
}

// StoreSession encrypts and atomically writes the session blob with 0600 perms.
func (s *EncryptedStorage) StoreSession(_ context.Context, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}
	enc, err := encrypt(s.Key, data)
	if err != nil {
		return fmt.Errorf("encrypt session: %w", err)
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, enc, 0o600); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	return os.Rename(tmp, s.Path)
}

func encrypt(key, plain []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	// Output layout: nonce || ciphertext+tag.
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func decrypt(key, blob []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(blob) < ns {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := blob[:ns], blob[ns:]
	return gcm.Open(nil, nonce, ct, nil)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// configDir returns ~/.config/tg-cleaner, creating it as needed.
func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "tg-cleaner")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// loadOrCreateKey returns the 32-byte AES key, preferring the OS keyring and
// falling back to a 0600 key file when no keyring backend is available.
func loadOrCreateKey() ([]byte, error) {
	if raw, err := keyring.Get(keyringService, keyringUser); err == nil {
		if key, derr := decodeKey(raw); derr == nil {
			return key, nil
		}
	}

	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}

	if err := keyring.Set(keyringService, keyringUser, encodeKey(key)); err == nil {
		return key, nil
	}

	// Keyring unavailable (e.g. headless Linux): fall back to a key file.
	dir, err := configDir()
	if err != nil {
		return nil, err
	}
	keyPath := filepath.Join(dir, "key")
	if existing, err := os.ReadFile(keyPath); err == nil && len(existing) == keySize {
		return existing, nil
	}
	fmt.Fprintln(os.Stderr, "tg-cleaner: OS keyring unavailable, storing session key in ~/.config/tg-cleaner/key")
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		return nil, fmt.Errorf("write key file: %w", err)
	}
	return key, nil
}

// DefaultStorage returns the encrypted session storage backed by the managed key.
func DefaultStorage() (*EncryptedStorage, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}
	key, err := loadOrCreateKey()
	if err != nil {
		return nil, err
	}
	return &EncryptedStorage{Path: filepath.Join(dir, "session.enc"), Key: key}, nil
}

// Logout removes the stored session and key from disk and keyring.
func Logout() error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, "session.enc")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Join(dir, "key"))
	_ = keyring.Delete(keyringService, keyringUser)
	return nil
}
