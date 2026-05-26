package cmd

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunUpgrade(t *testing.T) {
	oldVersion := Version
	Version = "0.0.5"
	defer func() { Version = oldVersion }()

	tmpDir := t.TempDir()
	stderr := &bytes.Buffer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.0.6"}`))
	}))
	defer srv.Close()

	writeFakeCommand(t, tmpDir, "npm", fakeCommandScript("cmd_args", ""))

	t.Setenv("PATH", tmpDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMPDIR", tmpDir)
	t.Setenv("TEMP", tmpDir)
	t.Setenv("TMP", tmpDir)
	t.Setenv("CODEX_HOME", filepath.Join(tmpDir, "codex"))
	t.Setenv("SYFT_UPDATE_LATEST_URL", srv.URL)

	resp, err := runUpgrade(context.Background(), strings.NewReader(""), stderr)
	if err != nil {
		t.Fatalf("runUpgrade returned error: %v", err)
	}
	if !resp.Upgraded {
		t.Fatal("upgraded = false, want true")
	}
	if got, want := resp.Package, "@orionarm/syft-cli"; got != want {
		t.Fatalf("package = %q, want %q", got, want)
	}
	if got, want := resp.CurrentVersion, "0.0.5"; got != want {
		t.Fatalf("current_version = %q, want %q", got, want)
	}
	if got, want := resp.LatestVersion, "0.0.6"; got != want {
		t.Fatalf("latest_version = %q, want %q", got, want)
	}
	if resp.SkillUpdated {
		t.Fatal("skill_updated = true, want false when no skill is installed")
	}

	argsPath := filepath.Join(tmpDir, "cmd_args")
	data, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatalf("read cmd args: %v", err)
	}
	if got := string(data); !strings.Contains(got, "install -g @orionarm/syft-cli@latest") {
		t.Fatalf("unexpected npm args: %q", got)
	}
}

func TestRunUpgradeRefreshesInstalledSkill(t *testing.T) {
	oldVersion := Version
	Version = "0.0.5"
	defer func() { Version = oldVersion }()

	tmpDir := t.TempDir()
	stderr := &bytes.Buffer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.0.6"}`))
	}))
	defer srv.Close()

	writeFakeCommand(t, tmpDir, "npm", fakeCommandScript("cmd_args", ""))
	writeFakeCommand(t, tmpDir, "syft", fakeCommandScript("syft_args", ""))

	codexHome := filepath.Join(tmpDir, "codex")
	skillDir := filepath.Join(codexHome, "skills", "syft-cli")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("mkdir skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("old"), 0o644); err != nil {
		t.Fatalf("write installed skill: %v", err)
	}

	t.Setenv("PATH", tmpDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMPDIR", tmpDir)
	t.Setenv("TEMP", tmpDir)
	t.Setenv("TMP", tmpDir)
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("SYFT_UPDATE_LATEST_URL", srv.URL)

	resp, err := runUpgrade(context.Background(), strings.NewReader(""), stderr)
	if err != nil {
		t.Fatalf("runUpgrade returned error: %v", err)
	}
	if !resp.Upgraded {
		t.Fatal("upgraded = false, want true")
	}
	if !resp.SkillUpdated {
		t.Fatal("skill_updated = false, want true")
	}
	if resp.SkillError != "" {
		t.Fatalf("skill_error = %q, want empty", resp.SkillError)
	}
	if got := stderr.String(); !strings.Contains(got, "Codex skill updated successfully.") {
		t.Fatalf("expected skill update success log, got %q", got)
	}

	syftArgsPath := filepath.Join(tmpDir, "syft_args")
	data, err := os.ReadFile(syftArgsPath)
	if err != nil {
		t.Fatalf("read syft args: %v", err)
	}
	if got := string(data); !strings.Contains(got, "install-skill --target codex") {
		t.Fatalf("unexpected syft args: %q", got)
	}
}

func TestRunUpgradeNoopWhenAlreadyLatest(t *testing.T) {
	oldVersion := Version
	Version = "0.0.6"
	defer func() { Version = oldVersion }()

	tmpDir := t.TempDir()
	stderr := &bytes.Buffer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.0.6"}`))
	}))
	defer srv.Close()

	writeFakeCommand(t, tmpDir, "npm", fakeCommandScript("cmd_args", ""))

	t.Setenv("SYFT_UPDATE_LATEST_URL", srv.URL)
	t.Setenv("TMPDIR", tmpDir)
	t.Setenv("TEMP", tmpDir)
	t.Setenv("TMP", tmpDir)

	resp, err := runUpgrade(context.Background(), strings.NewReader(""), stderr)
	if err != nil {
		t.Fatalf("runUpgrade returned error: %v", err)
	}
	if resp.Upgraded {
		t.Fatal("upgraded = true, want false")
	}
	if got, want := resp.CurrentVersion, "0.0.6"; got != want {
		t.Fatalf("current_version = %q, want %q", got, want)
	}
	if got, want := resp.LatestVersion, "0.0.6"; got != want {
		t.Fatalf("latest_version = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "cmd_args")); !os.IsNotExist(err) {
		t.Fatalf("npm should not have been invoked, stat err = %v", err)
	}
}

func writeFakeCommand(t *testing.T, dir string, name string, script string) {
	t.Helper()

	fileName := name
	if runtime.GOOS == "windows" {
		fileName = name + ".bat"
	}
	filePath := filepath.Join(dir, fileName)
	if err := os.WriteFile(filePath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake %s: %v", name, err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(filePath, 0o755); err != nil {
			t.Fatalf("chmod fake %s: %v", name, err)
		}
	}
}

func fakeCommandScript(outputName string, extra string) string {
	if runtime.GOOS == "windows" {
		return "@echo off\r\necho %* > %TMPDIR%\\" + outputName + "\r\n" + extra
	}
	return "#!/bin/sh\nprintf '%s ' \"$@\" > \"$TMPDIR/" + outputName + "\"\n" + extra
}
