package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSkillCodex(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("CODEX_HOME", tmpDir)

	result, err := installSkill("codex")
	if err != nil {
		t.Fatalf("installSkill returned error: %v", err)
	}

	expectedDir := filepath.Join(tmpDir, "skills", "syft-cli")
	if got, want := result.Path, expectedDir; got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
	if !result.Installed {
		t.Fatal("installed = false, want true")
	}
	if !result.Updated {
		t.Fatal("updated = false, want true on first install")
	}
	if got, want := result.Target, codexSkillTarget; got != want {
		t.Fatalf("target = %q, want %q", got, want)
	}
	if got, want := result.Usage, "$syft-cli"; got != want {
		t.Fatalf("usage = %q, want %q", got, want)
	}

	skillPath := filepath.Join(expectedDir, "SKILL.md")
	data, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read installed skill: %v", err)
	}
	if !strings.Contains(string(data), "name: syft-cli") {
		t.Fatalf("unexpected skill content: %s", string(data))
	}

	result2, err := installSkill("codex")
	if err != nil {
		t.Fatalf("second installSkill returned error: %v", err)
	}
	if result2.Updated {
		t.Fatal("updated = true, want false when skill content is unchanged")
	}
}

func TestInstallSkillUnsupportedTarget(t *testing.T) {
	if _, err := installSkill("claude"); err == nil {
		t.Fatal("expected unsupported target error, got nil")
	}
}
