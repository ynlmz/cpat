package cmd

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ynlmz/cpat/internal/clipboard"
	"github.com/ynlmz/cpat/internal/pathutil"
)

// Version is set at build time via ldflags: -X github.com/ynlmz/cpat/cmd.Version=x.y.z
var Version = "dev"

func version() string {
	if Version == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			return strings.TrimPrefix(info.Main.Version, "v")
		}
	}
	return Version
}

// NewRootCommand constructs the root cobra command with the given clipboard writer injected.
// This enables dependency injection for testing.
func NewRootCommand(w clipboard.Writer) *cobra.Command {
	var flagRelative bool
	var flagQuiet bool
	var flagNoNewline, flagRaw, flagStdout bool

	rootCmd := &cobra.Command{
		Use:           "cpat [flags] <file> [file...]",
		Short:         "Copy file paths to clipboard",
		Long:          "Copy existing file or directory paths, one per line. Paths are quoted for POSIX shells by default.",
		Version:       version(),
		Example:       "  cpat notes.txt\n  cpat -r --raw 'My Folder'\n  cpat --stdout -- -draft.txt",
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

			payload := pathutil.Format(paths, flagRaw, flagNoNewline)

			if !flagStdout {
				if err := w.Write(payload); err != nil {
					return fmt.Errorf("clipboard error: %w", err)
				}
			}
			if !flagQuiet {
				if _, err := fmt.Fprint(cmd.OutOrStdout(), payload); err != nil {
					return fmt.Errorf("write stdout: %w", err)
				}
			}
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&flagRelative, "relative", "r", false, "Copy relative path instead of absolute")
	rootCmd.Flags().BoolVarP(&flagQuiet, "quiet", "q", false, "Suppress output, only copy to clipboard")
	rootCmd.Flags().BoolVar(&flagNoNewline, "no-newline", false, "Do not append trailing newline")

	rootCmd.Flags().BoolVar(&flagRaw, "raw", false, "Print and copy literal paths without shell quoting")
	rootCmd.Flags().BoolVar(&flagStdout, "stdout", false, "Print paths without accessing the clipboard")
	rootCmd.MarkFlagsMutuallyExclusive("quiet", "stdout")
	rootCmd.AddCommand(newCompletionCmd())

	return rootCmd
}

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "completion [bash|zsh|fish]",
		Short:     "Generate shell completion script",
		ValidArgs: []string{"bash", "zsh", "fish"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(cmd.OutOrStdout())
			case "zsh":
				return cmd.Root().GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				return cmd.Root().GenFishCompletion(cmd.OutOrStdout(), true)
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
