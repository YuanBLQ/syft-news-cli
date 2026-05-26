package cmd

import (
	_ "embed"

	"github.com/spf13/cobra"
)

//go:embed help.md
var rootHelpMarkdown string

var helpCmd = &cobra.Command{
	Use:   "help",
	Short: "Show full markdown help",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Print(rootHelpMarkdown)
	},
}
