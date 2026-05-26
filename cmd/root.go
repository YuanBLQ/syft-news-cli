package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"syft_cli/internal/auth"
	"syft_cli/internal/client"
)

var rootCmd = &cobra.Command{
	Use:   "syft",
	Short: "Syft CLI. https://syft.ai",
	Long:  rootHelpMarkdown,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if shouldSkipUpgradeNotice(cmd) {
			return
		}
		maybePrintUpgradeNotice(cmd.Context(), os.Stderr)
		maybePrintCodexSkillNotice(os.Stderr)
	},
}

func Execute() {
	rootCmd.SilenceUsage = true
	rootCmd.SetHelpCommand(helpCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(globalSearchCmd)
	rootCmd.AddCommand(followingCmd)
	rootCmd.AddCommand(topCmd)
	rootCmd.AddCommand(installSkillCmd)
	rootCmd.AddCommand(upgradeCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(helpCmd)
	if err := rootCmd.Execute(); err != nil {
		if errors.Is(err, auth.ErrNotLoggedIn) {
			printError("Unauthorized")
			os.Exit(1)
		}
		printError(err.Error())
		os.Exit(1)
	}
}

func apiClient() *client.Client {
	return client.NewClient(client.DefaultAPIBaseURL())
}

func authStore() *auth.Store {
	return auth.NewStore()
}

func printJSON(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, `{"ok":false,"error":"failed to marshal json: %s"}`+"\n", err)
		return
	}
	fmt.Println(string(data))
}

func printSuccess(data any) {
	printJSON(map[string]any{
		"ok":    true,
		"error": nil,
		"data":  data,
	})
}

func printError(msg string) {
	printJSON(map[string]any{
		"ok":    false,
		"error": msg,
		"data":  nil,
	})
}

func shouldSkipUpgradeNotice(cmd *cobra.Command) bool {
	switch cmd.Name() {
	case "status", "following", "search", "global-search", "top":
		return false
	default:
		return true
	}
}
