package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"syft_cli/internal/auth"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current login status",
	RunE: func(cmd *cobra.Command, args []string) error {
		store := authStore()
		record, err := store.Load()
		if err != nil {
			if errors.Is(err, auth.ErrNotLoggedIn) {
				printSuccess(map[string]any{
					"logged_in": false,
				})
				return nil
			}
			return err
		}

		c := apiClient()
		resp, err := c.Status(cmd.Context(), record.APIKey)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}
