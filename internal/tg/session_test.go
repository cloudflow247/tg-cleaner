package tg

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/gotd/td/session"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := testKey(t)
	plain := []byte("super secret telegram session blob \x00\x01\x02")

	enc, err := encrypt(key, plain)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if bytes.Contains(enc, plain) {
		t.Fatal("ciphertext leaks plaintext")
	}

	got, err := decrypt(key, enc)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("round-trip mismatch: %q != %q", got, plain)
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	enc, err := encrypt(testKey(t), []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decrypt(testKey(t), enc); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
}

func TestStorageRoundTrip(t *testing.T) {
	s := &EncryptedStorage{Path: filepath.Join(t.TempDir(), "session.enc"), Key: testKey(t)}
	ctx := context.Background()

	want := []byte("session-bytes")
	if err := s.StoreSession(ctx, want); err != nil {
		t.Fatalf("store: %v", err)
	}
	got, err := s.LoadSession(ctx)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLoadMissingReturnsErrNotFound(t *testing.T) {
	s := &EncryptedStorage{Path: filepath.Join(t.TempDir(), "absent.enc"), Key: testKey(t)}
	if _, err := s.LoadSession(context.Background()); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("expected session.ErrNotFound, got %v", err)
	}
}
