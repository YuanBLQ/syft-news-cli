package cmd

import (
	"github.com/spf13/cobra"
	"syft_cli/internal/auth"
)

var (
	searchLimit  int
	searchRerank int
	searchDays   int
	searchRich   bool
)

var searchCmd = &cobra.Command{
	Use:   "search <query> --limit 10 [--rerank 5] --days 14 [--rich]",
	Short: "Search your user news pool",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, err := auth.EnsureApiKey()
		if err != nil {
			return err
		}
		c := apiClient()
		resp, err := c.Search(
			cmd.Context(),
			apiKey,
			args[0],
			searchLimit,
			searchRerank,
			searchDays,
			searchRich,
		)
		if err != nil {
			return err
		}
		printSuccess(resp)
		return nil
	},
}

func init() {
	searchCmd.Flags().IntVar(&searchLimit, "limit", 10, "max returned items")
	searchCmd.Flags().IntVar(&searchRerank, "rerank", 0, "final result size after rerank, requires paid account")
	searchCmd.Flags().IntVar(&searchDays, "days", 14, "recent days window")
	searchCmd.Flags().BoolVar(&searchRich, "rich", false, "return richer summary/refs")
}
