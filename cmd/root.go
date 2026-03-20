package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ynlmz/cpat/internal/clipboard"
	"github.com/ynlmz/cpat/internal/pathutil"
)

// Version is set at build time via ldflags: -X github.com/ynlmz/cpat/cmd.Version=x.y.z
var Version = "0.1.0"

// NewRootCommand constructs the root cobra command with the given clipboard writer injected.
// This enables dependency injection for testing.
func NewRootCommand(w clipboard.Writer) *cobra.Command {
	var flagRelative  bool
	var flagQuiet     bool
	var flagNoNewline bool

	rootCmd := &cobra.Command{
		Use:           "cpat [flags] <file> [file...]",
		Short:         "Copy file paths to clipboard",
		Long:          "cpat copies the absolute path of one or more files or directories to the system clipboard.\n\nTab completion is supported for all major shells (bash, zsh, fish).",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var relativeBase string
			if flagRelative {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("cannot get working directory: %w", err)
				}
				relativeBase = cwd
			}

			paths, err := pathutil.ResolveArgs(args, relativeBase)
			if err != nil {
				return err
			}

			payload := pathutil.BuildPayload(paths, flagNoNewline)

			if err := w.Write(payload); err != nil {
				return fmt.Errorf("clipboard error: %w", err)
			}

			if !flagQuiet {
				fmt.Fprint(cmd.OutOrStdout(), payload)
			}
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&flagRelative, "relative", "r", false, "Copy relative path instead of absolute")
	rootCmd.Flags().BoolVarP(&flagQuiet, "quiet", "q", false, "Suppress output, only copy to clipboard")
	rootCmd.Flags().BoolVar(&flagNoNewline, "no-newline", false, "Do not append trailing newline")

	rootCmd.AddCommand(newCompletionCmd())

	return rootCmd
}

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "completion [bash|zsh|fish]",
		Short:     "Generate shell completion script",
		ValidArgs: []string{"bash", "zsh", "fish"},
		Args:      cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			}
			return nil
		},
	}
}

// Execute is the entry point called from main.go.
func Execute(w clipboard.Writer) {
	rootCmd := NewRootCommand(w)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "cpat: "+err.Error())
		os.Exit(1)
	}
}
