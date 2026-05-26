package cmd

import (
	"github.com/spf13/cobra"
	"syft_cli/internal/auth"
)

var followingCmd = &cobra.Command{
	Use:   "following",
	Short: "Show followed topics",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, err := auth.EnsureApiKey()
		if err != nil {
			return err
		}

		c := apiClient()
		resp, err := c.Following(cmd.Context(), apiKey)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}
