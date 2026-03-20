package pathutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var shellUnsafeChars = " \t\n!\"#$&'()*+,;<=>?[\\]^`{|}~"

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
		if strings.HasPrefix(arg, "~") {
			return nil, errors.New("tilde expansion is not supported: use full paths (e.g. /Users/you/file)")
		}
		abs, err := filepath.Abs(arg)
		if err != nil {
			return nil, fmt.Errorf("cannot resolve path %q: %w", arg, err)
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("path does not exist: %s", abs)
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
	formatted := make([]string, 0, len(paths))
	for _, path := range paths {
		formatted = append(formatted, ShellEscapePath(path))
	}

	joined := strings.Join(formatted, "\n")
	if !noNewline {
		joined += "\n"
	}
	return joined
}

func ShellEscapePath(path string) string {
	if !strings.ContainsAny(path, shellUnsafeChars) {
		return path
	}

	if !strings.Contains(path, "'") {
		return "'" + path + "'"
	}

	var builder strings.Builder
	for _, r := range path {
		if strings.ContainsRune(shellUnsafeChars, r) {
			builder.WriteRune('\\')
		}
		builder.WriteRune(r)
	}

	return builder.String()
}
