package cmd

import (
	"github.com/spf13/cobra"
	"syft_cli/internal/auth"
)

var (
	globalSearchLimit  int
	globalSearchRerank int
	globalSearchDays   int
	globalSearchRich   bool
)

var globalSearchCmd = &cobra.Command{
	Use:   "global-search <query> --limit 10 [--rerank 5] --days 3 [--rich]",
	Short: "Search global news pool",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, err := auth.EnsureApiKey()
		if err != nil {
			return err
		}
		c := apiClient()
		resp, err := c.GlobalSearch(
			cmd.Context(),
			apiKey,
			args[0],
			globalSearchLimit,
			globalSearchRerank,
			globalSearchDays,
			globalSearchRich,
		)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}

func init() {
	globalSearchCmd.Flags().IntVar(&globalSearchLimit, "limit", 10, "max returned items")
	globalSearchCmd.Flags().IntVar(&globalSearchRerank, "rerank", 0, "final result size after rerank, requires paid account")
	globalSearchCmd.Flags().IntVar(&globalSearchDays, "days", 3, "recent days window")
	globalSearchCmd.Flags().BoolVar(&globalSearchRich, "rich", false, "return richer summary/refs")
}
