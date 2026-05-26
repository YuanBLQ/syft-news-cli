package auth

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSaveLoadDeleteAndEnsureAPIKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	store := NewStore()
	record := Record{
		APIKey:    "syft_cli_test_key",
		KeyHint:   "syft_cli_tes..._key",
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}

	if err := store.Save(record); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".syftcli", "auth.json")); err != nil {
		t.Fatalf("auth file missing: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if loaded.APIKey != record.APIKey {
		t.Fatalf("APIKey = %q, want %q", loaded.APIKey, record.APIKey)
	}

	apiKey, err := EnsureApiKey()
	if err != nil {
		t.Fatalf("EnsureApiKey returned error: %v", err)
	}
	if apiKey != record.APIKey {
		t.Fatalf("EnsureApiKey = %q, want %q", apiKey, record.APIKey)
	}

	if err := store.Delete(); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if _, err := store.Load(); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("Load after delete error = %v, want %v", err, ErrNotLoggedIn)
	}
}
