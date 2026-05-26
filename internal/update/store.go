package update

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	CheckedAt            time.Time `json:"checked_at"`
	LatestVersion        string    `json:"latest_version"`
	SkillNoticeAt        time.Time `json:"skill_notice_at,omitempty"`
	SkillLocalChecksum   string    `json:"skill_local_checksum,omitempty"`
	SkillBuiltinChecksum string    `json:"skill_builtin_checksum,omitempty"`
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
	return filepath.Join(s.dir(), "update.json")
}

func (s *Store) Load() (State, error) {
	var state State
	data, err := os.ReadFile(s.Path())
	if err != nil {
		if os.IsNotExist(err) {
			return state, nil
		}
		return state, fmt.Errorf("read update file: %w", err)
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, fmt.Errorf("parse update file: %w", err)
	}
	return state, nil
}

func (s *Store) Save(state State) error {
	if err := os.MkdirAll(s.dir(), 0o700); err != nil {
		return fmt.Errorf("create update dir: %w", err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal update state: %w", err)
	}
	if err := os.WriteFile(s.Path(), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write update file: %w", err)
	}
	return nil
}

func ShouldCheck(now, checkedAt time.Time, interval time.Duration) bool {
	if interval <= 0 {
		return true
	}
	if checkedAt.IsZero() {
		return true
	}
	return now.Sub(checkedAt) >= interval
}
