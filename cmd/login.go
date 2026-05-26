package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"syft_cli/internal/auth"
)

// DO not try to open browser in NON-Gui env.
func shouldAutoOpenBrowser() bool {
	switch runtime.GOOS {
	case "darwin", "windows":
		return true
	default:
		return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
	}
}

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login in to syft.ai",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := apiClient()
		store := authStore()

		codeResp, err := c.IssueCode(cmd.Context())
		if err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "Visiting %s\n", codeResp.LoginURL)
		if shouldAutoOpenBrowser() {
			_ = browser.OpenURL(codeResp.LoginURL)
		} else {
			fmt.Fprintln(os.Stderr, "No GUI browser detected, please open the URL manually.")
		}

		ctx, cancel := context.WithDeadline(
			cmd.Context(),
			time.Unix(codeResp.ExpiresAt, 0),
		)
		defer cancel()

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			pollResp, err := c.PollCode(ctx, codeResp.Code)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
					return fmt.Errorf("login timeout")
				}
				select {
				case <-ctx.Done():
					return fmt.Errorf("login timeout")
				case <-ticker.C:
					continue
				}
			}

			switch pollResp.Status {
			case "pending":
			case "authorized":
				if pollResp.APIKey == "" {
					return fmt.Errorf("empty api key returned")
				}
				record := auth.Record{
					APIKey:    pollResp.APIKey,
					KeyHint:   auth.KeyHint(pollResp.APIKey),
					CreatedAt: time.Now().UTC(),
				}
				if err := store.Save(record); err != nil {
					return err
				}
				statusResp, err := c.Status(cmd.Context(), record.APIKey)
				if err != nil {
					return err
				}
				printSuccess(statusResp)
				return nil
			case "claimed":
				return fmt.Errorf("login code already claimed")
			case "expired":
				return fmt.Errorf("login code expired")
			default:
				return fmt.Errorf("unexpected login status: %s", pollResp.Status)
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("login timeout")
			case <-ticker.C:
			}
		}
	},
}
