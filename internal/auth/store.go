package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrNotLoggedIn = errors.New("not logged in")

type Record struct {
	APIKey    string    `json:"api_key"`
	KeyHint   string    `json:"key_hint"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) dir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".syftcli"
	}
	return filepath.Join(home, ".syftcli")
}

func (s *Store) Path() string {
	return filepath.Join(s.dir(), "auth.json")
}

func (s *Store) Save(record Record) error {
	if err := os.MkdirAll(s.dir(), 0o700); err != nil {
		return fmt.Errorf("create auth dir: %w", err)
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal auth record: %w", err)
	}
	if err := os.WriteFile(s.Path(), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write auth file: %w", err)
	}
	return nil
}

func (s *Store) Load() (Record, error) {
	var record Record
	data, err := os.ReadFile(s.Path())
	if err != nil {
		if os.IsNotExist(err) {
			return record, ErrNotLoggedIn
		}
		return record, fmt.Errorf("read auth file: %w", err)
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return record, fmt.Errorf("parse auth file: %w", err)
	}
	if record.APIKey == "" {
		return record, ErrNotLoggedIn
	}
	return record, nil
}

func (s *Store) Delete() error {
	if err := os.Remove(s.Path()); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete auth file: %w", err)
	}
	return nil
}

func KeyHint(apiKey string) string {
	if len(apiKey) <= 18 {
		return apiKey
	}
	return apiKey[:13] + "..." + apiKey[len(apiKey)-4:]
}

func EnsureApiKey() (string, error) {
	store := NewStore()
	record, err := store.Load()
	if err != nil {
		return "", err
	}
	return record.APIKey, nil
}
