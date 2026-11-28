// Package cli defines the bento-layout command tree.
package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/EKaverinskyi/bento-layout/internal/version"
)

// NewRootCmd builds the root command. Output streams are injected for testing.
func NewRootCmd(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "bento-layout",
		Short:         "Create and check a standard folder layout for a portable drive",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		// Runnable so that, with TraverseChildren, an unknown command is an
		// error instead of silently printing help.
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())
			}
			return cmd.Help()
		},
	}
	// Flags before a subcommand name belong to the parent command, not the
	// subcommand ("env --layout x install" must not run install).
	root.TraverseChildren = true
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetVersionTemplate("bento-layout {{.Version}}\n")
	root.AddCommand(newVersionCmd(), newInitCmd(), newCheckCmd(), newEnvCmd())
	return root
}

// Execute runs the CLI with args and returns the process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := NewRootCmd(stdout, stderr)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		_, _ = io.WriteString(stderr, "Error: "+err.Error()+"\n")
		return 1
	}
	return 0
}
