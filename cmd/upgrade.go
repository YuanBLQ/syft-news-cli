package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"syft_cli/internal/update"
)

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade syft to the latest npm version",
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := runUpgrade(cmd.Context(), os.Stdin, os.Stderr)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}

type upgradeResult struct {
	Upgraded       bool   `json:"upgraded"`
	Package        string `json:"package"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	SkillUpdated   bool   `json:"skill_updated"`
	SkillError     string `json:"skill_error,omitempty"`
}

func runUpgrade(
	ctx context.Context,
	stdin io.Reader,
	stderr io.Writer,
) (upgradeResult, error) {
	checker := update.NewChecker()
	latestVersion, err := checker.LatestVersion(ctx)
	if err != nil {
		return upgradeResult{}, fmt.Errorf("check latest version: %w", err)
	}

	result := upgradeResult{
		Upgraded:       false,
		Package:        update.PackageName,
		CurrentVersion: Version,
		LatestVersion:  latestVersion,
	}
	if !update.IsNewerVersion(latestVersion, Version) {
		return result, nil
	}

	npmPath, err := exec.LookPath("npm")
	if err != nil {
		return upgradeResult{}, fmt.Errorf("npm not found in PATH")
	}

	cmd := exec.CommandContext(ctx, npmPath, "install", "-g", update.PackageName+"@latest")
	cmd.Stdin = stdin
	cmd.Stdout = stderr
	cmd.Stderr = stderr
	cmd.Env = os.Environ()

	if err := cmd.Run(); err != nil {
		return upgradeResult{}, fmt.Errorf("upgrade failed: %w", err)
	}

	result.Upgraded = true
	skillInstalled, err := codexSkillInstalled()
	if err != nil {
		result.SkillError = err.Error()
		return result, nil
	}
	if !skillInstalled {
		return result, nil
	}

	updated, err := refreshInstalledCodexSkill(ctx)
	if err != nil {
		result.SkillError = err.Error()
		return result, nil
	}
	result.SkillUpdated = updated
	if updated && stderr != nil {
		fmt.Fprintln(stderr, "Codex skill updated successfully.")
	}
	return result, nil
}

func codexSkillInstalled() (bool, error) {
	skillDir, err := resolveCodexSkillDir()
	if err != nil {
		return false, err
	}
	skillPath := filepath.Join(skillDir, "SKILL.md")
	_, err = os.Stat(skillPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("check installed skill: %w", err)
}

func refreshInstalledCodexSkill(ctx context.Context) (bool, error) {
	syftPath, err := exec.LookPath("syft")
	if err != nil {
		return false, fmt.Errorf("find syft in PATH: %w", err)
	}

	cmd := exec.CommandContext(ctx, syftPath, "install-skill", "--target", "codex")
	cmd.Env = append(os.Environ(), "SYFT_SKIP_UPDATE_CHECK=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if msg == "" {
			return false, fmt.Errorf("refresh installed skill: %w", err)
		}
		return false, fmt.Errorf("refresh installed skill: %s", msg)
	}
	return true, nil
}
