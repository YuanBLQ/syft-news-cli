package cmd

import (
	"github.com/spf13/cobra"
	"syft_cli/internal/auth"
)

var (
	topTopicID int64
	topLimit   int
	topPage    int
	topDays    int
	topRich    bool
)

var topCmd = &cobra.Command{
	Use:   "top",
	Short: "Show top stories from your news pool",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, err := auth.EnsureApiKey()
		if err != nil {
			return err
		}

		c := apiClient()
		resp, err := c.Top(
			cmd.Context(),
			apiKey,
			topTopicID,
			topLimit,
			topPage,
			topDays,
			topRich,
		)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}

func init() {
	topCmd.Flags().Int64Var(&topTopicID, "topic-id", 0, "filter by followed topic id")
	topCmd.Flags().IntVar(&topLimit, "limit", 10, "max returned items")
	topCmd.Flags().IntVar(&topPage, "page", 1, "page number, max 50")
	topCmd.Flags().IntVar(&topDays, "days", 1, "recent days window")
	topCmd.Flags().BoolVar(&topRich, "rich", false, "return richer summary/refs")
}
