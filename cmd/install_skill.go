package cmd

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const codexSkillTarget = "codex"

type installSkillResult struct {
	Target    string `json:"target"`
	Path      string `json:"path"`
	Installed bool   `json:"installed"`
	Updated   bool   `json:"updated"`
	Usage     string `json:"usage"`
}

var installSkillTarget string

//go:embed skill_assets/codex/syft-cli/SKILL.md
var codexSyftSkill string

var installSkillCmd = &cobra.Command{
	Use:   "install-skill",
	Short: "Install the Syft skill for Codex",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := installSkill(installSkillTarget)
		if err != nil {
			return err
		}
		printSuccess(result)
		return nil
	},
}

func init() {
	installSkillCmd.Flags().StringVar(
		&installSkillTarget,
		"target",
		codexSkillTarget,
		"skill target (currently only supports codex)",
	)
}

func installSkill(target string) (installSkillResult, error) {
	target = strings.ToLower(strings.TrimSpace(target))
	if target == "" {
		target = codexSkillTarget
	}
	if target != codexSkillTarget {
		return installSkillResult{}, fmt.Errorf(
			"unsupported skill target: %s (currently only supports codex)",
			target,
		)
	}
	return installCodexSkill()
}

func installCodexSkill() (installSkillResult, error) {
	skillDir, err := resolveCodexSkillDir()
	if err != nil {
		return installSkillResult{}, err
	}
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return installSkillResult{}, fmt.Errorf("create skill directory: %w", err)
	}

	skillPath := filepath.Join(skillDir, "SKILL.md")
	skillBytes := []byte(codexSyftSkill)

	updated := true
	existing, err := os.ReadFile(skillPath)
	if err == nil {
		updated = !bytes.Equal(existing, skillBytes)
	} else if !errors.Is(err, os.ErrNotExist) {
		return installSkillResult{}, fmt.Errorf("read existing skill: %w", err)
	}

	if updated {
		if err := os.WriteFile(skillPath, skillBytes, 0o644); err != nil {
			return installSkillResult{}, fmt.Errorf("write skill file: %w", err)
		}
	}

	return installSkillResult{
		Target:    codexSkillTarget,
		Path:      skillDir,
		Installed: true,
		Updated:   updated,
		Usage:     "$syft-cli",
	}, nil
}

func resolveCodexSkillDir() (string, error) {
	codexHome := strings.TrimSpace(os.Getenv("CODEX_HOME"))
	if codexHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		codexHome = filepath.Join(homeDir, ".codex")
	}

	if !filepath.IsAbs(codexHome) {
		absPath, err := filepath.Abs(codexHome)
		if err != nil {
			return "", fmt.Errorf("resolve CODEX_HOME: %w", err)
		}
		codexHome = absPath
	}

	return filepath.Join(codexHome, "skills", "syft-cli"), nil
}

func checksumBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func builtinCodexSkillChecksum() string {
	return checksumBytes([]byte(codexSyftSkill))
}

func installedCodexSkillChecksum() (string, bool, error) {
	skillDir, err := resolveCodexSkillDir()
	if err != nil {
		return "", false, err
	}
	skillPath := filepath.Join(skillDir, "SKILL.md")
	data, err := os.ReadFile(skillPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("read installed skill: %w", err)
	}
	return checksumBytes(data), true, nil
}
