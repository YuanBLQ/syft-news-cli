package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"syft_cli/internal/update"
)

const updateCheckInterval = 24 * time.Hour

func maybePrintUpgradeNotice(ctx context.Context, stderr io.Writer) {
	if stderr == nil {
		return
	}
	if os.Getenv("SYFT_SKIP_UPDATE_CHECK") != "" {
		return
	}
	if Version == "" || Version == "dev" {
		return
	}

	store := update.NewStore()
	state, err := store.Load()
	if err != nil {
		return
	}

	now := time.Now().UTC()
	if !update.ShouldCheck(now, state.CheckedAt, updateCheckInterval) {
		return
	}

	checker := update.NewChecker()
	latestVersion, err := checker.LatestVersion(ctx)
	if err != nil {
		return
	}

	state.CheckedAt = now
	state.LatestVersion = latestVersion
	_ = store.Save(state)

	if update.IsNewerVersion(latestVersion, Version) {
		fmt.Fprintf(
			stderr,
			"New syft version available: %s (current: %s). Run: syft upgrade\n",
			latestVersion,
			Version,
		)
	}
}

func maybePrintCodexSkillNotice(stderr io.Writer) {
	if stderr == nil {
		return
	}
	if os.Getenv("SYFT_SKIP_UPDATE_CHECK") != "" {
		return
	}
	if Version == "" || Version == "dev" {
		return
	}

	localChecksum, installed, err := installedCodexSkillChecksum()
	if err != nil || !installed {
		return
	}

	builtinChecksum := builtinCodexSkillChecksum()
	if localChecksum == builtinChecksum {
		return
	}

	store := update.NewStore()
	state, err := store.Load()
	if err != nil {
		return
	}

	now := time.Now().UTC()
	sameMismatch := state.SkillLocalChecksum == localChecksum &&
		state.SkillBuiltinChecksum == builtinChecksum
	if sameMismatch && !update.ShouldCheck(now, state.SkillNoticeAt, updateCheckInterval) {
		return
	}

	fmt.Fprintln(
		stderr,
		"Installed Codex skill differs from the built-in skill bundled with this syft binary.",
	)
	state.SkillNoticeAt = now
	state.SkillLocalChecksum = localChecksum
	state.SkillBuiltinChecksum = builtinChecksum
	_ = store.Save(state)
}
