package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"syft_cli/internal/auth"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Revoke current API key and remove local auth file",
	RunE: func(cmd *cobra.Command, args []string) error {
		store := authStore()
		record, err := store.Load()
		if err != nil {
			if errors.Is(err, auth.ErrNotLoggedIn) {
				printSuccess(map[string]any{
					"logged_out": false,
				})
				return nil
			}
			return err
		}

		c := apiClient()
		resp, err := c.Logout(cmd.Context(), record.APIKey)
		if err != nil {
			return err
		}
		if err := store.Delete(); err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}
