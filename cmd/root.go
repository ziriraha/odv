package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/ziriraha/odv/lib"
	"github.com/ziriraha/odv/views"
)

var rootCmd = &cobra.Command{
	Use:           "odv",
	Short:         "An all in one tool for Odoo development.",
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	ctx, stop := signal.NotifyContext(lib.CommandContext, os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopCancel := context.AfterFunc(ctx, lib.CancelCommands)
	defer stopCancel()
	defer lib.StopCommandsAndWait()

	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
	rootCmd.SetErrPrefix(views.ErrorStyle.Render("ERROR "))

	err := rootCmd.ExecuteContext(lib.CommandContext)
	if lib.CommandContext.Err() != nil || ctx.Err() != nil {
		lib.StopCommandsAndWait()
		rootCmd.PrintErrln("Cancelled.")
		os.Exit(130)
	}
	if err != nil {
		lib.StopCommandsAndWait()
		rootCmd.PrintErrln(err)
		os.Exit(1)
	}
}
