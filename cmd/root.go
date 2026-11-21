package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/ziriraha/odv/views"
)

var rootCmd = &cobra.Command{
	Use:           "odv",
	Short:         "An all in one tool for Odoo development.",
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
	rootCmd.SetErrPrefix(views.ErrorStyle.Render("ERROR "))

	if err := rootCmd.Execute(); err != nil {
		rootCmd.PrintErrln(err)
		os.Exit(1)
	}
}
