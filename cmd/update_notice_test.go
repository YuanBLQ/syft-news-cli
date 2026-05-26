package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaybePrintCodexSkillNoticeThrottled(t *testing.T) {
	oldVersion := Version
	Version = "0.0.6"
	defer func() { Version = oldVersion }()

	tmpDir := t.TempDir()
	codexHome := filepath.Join(tmpDir, "codex")
	t.Setenv("HOME", tmpDir)
	t.Setenv("CODEX_HOME", codexHome)

	skillDir := filepath.Join(codexHome, "skills", "syft-cli")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("mkdir skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("old skill"), 0o644); err != nil {
		t.Fatalf("write old skill: %v", err)
	}

	var stderr bytes.Buffer
	maybePrintCodexSkillNotice(&stderr)
	if got := stderr.String(); !strings.Contains(got, "differs from the built-in skill bundled with this syft binary") {
		t.Fatalf("expected skill notice, got %q", got)
	}

	stderr.Reset()
	maybePrintCodexSkillNotice(&stderr)
	if got := stderr.String(); got != "" {
		t.Fatalf("expected throttled notice to be empty, got %q", got)
	}
}

func TestMaybePrintCodexSkillNoticeNoopWhenAligned(t *testing.T) {
	oldVersion := Version
	Version = "0.0.6"
	defer func() { Version = oldVersion }()

	tmpDir := t.TempDir()
	codexHome := filepath.Join(tmpDir, "codex")
	t.Setenv("HOME", tmpDir)
	t.Setenv("CODEX_HOME", codexHome)

	if _, err := installCodexSkill(); err != nil {
		t.Fatalf("installCodexSkill returned error: %v", err)
	}

	var stderr bytes.Buffer
	maybePrintCodexSkillNotice(&stderr)
	if got := stderr.String(); got != "" {
		t.Fatalf("expected no notice for aligned skill, got %q", got)
	}
}
