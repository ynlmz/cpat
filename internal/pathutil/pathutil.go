package pathutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const shellUnsafeChars = " \t\n\r!\"#$&'()*;<=>?[\\]^`{|}~"

// ResolveArgs converts a slice of input args into absolute or relative paths.
// relativeBase: if non-empty, compute relative paths from this base.
// Returns paths in same order as args, or error if ANY arg is invalid.
// On error, nothing is returned — no partial success.
func ResolveArgs(args []string, relativeBase string) ([]string, error) {
	results := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "" {
			return nil, errors.New("empty argument is not allowed")
		}
		if arg == "~" || strings.HasPrefix(arg, "~/") {
			return nil, errors.New("tilde expansion is not supported: use full paths (e.g. /Users/you/file)")
		}
		abs, err := filepath.Abs(arg)
		if err != nil {
			return nil, fmt.Errorf("cannot resolve path %q: %w", arg, err)
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("cannot access %q: %w", abs, errors.Unwrap(err))
		}
		if relativeBase != "" {
			rel, err := filepath.Rel(relativeBase, abs)
			if err != nil {
				return nil, fmt.Errorf("cannot compute relative path for %q from %q: %w", arg, relativeBase, err)
			}
			results = append(results, rel)
		} else {
			results = append(results, abs)
		}
	}
	return results, nil
}

// BuildPayload joins paths with newlines.
// If noNewline is true, no trailing newline is added.
// Single path with noNewline=false → "path\n"
// Multiple paths with noNewline=false → "path1\npath2\n"
func BuildPayload(paths []string, noNewline bool) string {
	return Format(paths, false, noNewline)
}

// Format emits one path per line, optionally preserving literal characters.
func Format(paths []string, raw, noNewline bool) string {
	formatted := make([]string, 0, len(paths))
	for _, path := range paths {
		if !raw {
			path = ShellEscapePath(path)
		}
		formatted = append(formatted, path)
	}

	joined := strings.Join(formatted, "\n")
	if !noNewline {
		joined += "\n"
	}
	return joined
}

func ShellEscapePath(path string) string {
	if path == "" {
		return "''"
	}

	if !strings.ContainsAny(path, shellUnsafeChars) {
		return path
	}

	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
