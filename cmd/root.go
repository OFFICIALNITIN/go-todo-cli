package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"gitub.com/OFFICIALNITIN/go-todo-cli/pkg/cli"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "CLI Todo Manager",
	Long:  `A production-grade CLI tool to manage your tasks`,
}

func Execute() {
	cli.RegisterCommands(rootCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
