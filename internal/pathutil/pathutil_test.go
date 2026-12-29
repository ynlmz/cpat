package pathutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveArgs(t *testing.T) {
	tempDir := t.TempDir()
	existingFile := filepath.Join(tempDir, "test.txt")
	if err := os.WriteFile(existingFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name         string
		args         []string
		relativeBase string
		wantErr      bool
		errContains  string
		validate     func(t *testing.T, got []string, tempDir string)
	}{
		{
			name:         "existing file returns absolute path",
			args:         []string{existingFile},
			relativeBase: "",
			wantErr:      false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 1 {
					t.Fatalf("expected 1 result, got %d", len(got))
				}
				if got[0] != existingFile {
					t.Errorf("expected %s, got %s", existingFile, got[0])
				}
			},
		},
		{
			name:         "single valid relative arg returns cwd-based absolute",
			args:         []string{"."},
			relativeBase: "",
			wantErr:      false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 1 {
					t.Fatalf("expected 1 result, got %d", len(got))
				}
				abs, _ := filepath.Abs(".")
				if got[0] != abs {
					t.Errorf("expected %s, got %s", abs, got[0])
				}
			},
		},
		{
			name:         "multiple valid args returns multiple paths in order",
			args:         []string{".", ".."},
			relativeBase: "",
			wantErr:      false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 2 {
					t.Fatalf("expected 2 results, got %d", len(got))
				}
				one, _ := filepath.Abs(".")
				two, _ := filepath.Abs("..")
				if got[0] != one || got[1] != two {
					t.Errorf("expected [%s, %s], got [%s, %s]", one, two, got[0], got[1])
				}
			},
		},
		{
			name:         "empty string arg returns error containing empty",
			args:         []string{""},
			relativeBase: "",
			wantErr:      true,
			errContains:  "empty",
		},
		{
			name:         "tilde arg returns error containing tilde",
			args:         []string{"~/something"},
			relativeBase: "",
			wantErr:      true,
			errContains:  "tilde",
		},
		{
			name:         "nonexistent path returns wrapped access error",
			args:         []string{"/nonexistent_path_xyz_12345/file.txt"},
			relativeBase: "",
			wantErr:      true,
			errContains:  "cannot access",
		},
		{
			name:         "relativeBase set returns relative path",
			args:         []string{existingFile},
			relativeBase: tempDir,
			wantErr:      false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 1 {
					t.Fatalf("expected 1 result, got %d", len(got))
				}
				if got[0] != "test.txt" {
					t.Errorf("expected 'test.txt', got %s", got[0])
				}
			},
		},
		{
			name:         "relativeBase set with multiple args returns multiple relative paths",
			args:         []string{existingFile, tempDir},
			relativeBase: tempDir,
			wantErr:      false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 2 {
					t.Fatalf("expected 2 results, got %d", len(got))
				}
				if got[0] != "test.txt" || got[1] != "." {
					t.Errorf("expected [test.txt, .], got [%s, %s]", got[0], got[1])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveArgs(tt.args, tt.relativeBase)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolveArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("expected error containing %q, got %v", tt.errContains, err)
				}
			} else {
				if tt.validate != nil {
					tt.validate(t, got, tempDir)
				}
			}
		})
	}
}

func TestBuildPayload(t *testing.T) {
	tests := []struct {
		name      string
		paths     []string
		noNewline bool
		expected  string
	}{
		{
			name:      "single path with noNewline=false ends with newline",
			paths:     []string{"/path/one"},
			noNewline: false,
			expected:  "/path/one\n",
		},
		{
			name:      "single unsafe path without apostrophe is single quoted",
			paths:     []string{"/path/More to Read.pdf"},
			noNewline: false,
			expected:  "'/path/More to Read.pdf'\n",
		},
		{
			name:      "single path with apostrophe uses POSIX single-quote escaping",
			paths:     []string{"/path/it's mine.txt"},
			noNewline: false,
			expected:  "'/path/it'\\''s mine.txt'\n",
		},
		{
			name:      "multiple unsafe paths preserve per-path formatting",
			paths:     []string{"/path/More to Read.pdf", "/path/it's mine.txt"},
			noNewline: false,
			expected:  "'/path/More to Read.pdf'\n'/path/it'\\''s mine.txt'\n",
		},
		{
			name:      "empty path is shell escaped as empty single-quoted string",
			paths:     []string{""},
			noNewline: false,
			expected:  "''\n",
		},
		{
			name:      "newline in path remains inside single quotes",
			paths:     []string{"/path/line1\nline2.txt"},
			noNewline: true,
			expected:  "'/path/line1\nline2.txt'",
		},
		{
			name:      "single path with noNewline=true has no trailing newline",
			paths:     []string{"/path/one"},
			noNewline: true,
			expected:  "/path/one",
		},
		{
			name:      "multiple paths with noNewline=false joined with newline and trailing newline",
			paths:     []string{"/path/one", "/path/two"},
			noNewline: false,
			expected:  "/path/one\n/path/two\n",
		},
		{
			name:      "multiple paths with noNewline=true no trailing newline",
			paths:     []string{"/path/one", "/path/two"},
			noNewline: true,
			expected:  "/path/one\n/path/two",
		},
		{
			name:      "empty paths slice with noNewline=false returns single newline",
			paths:     []string{},
			noNewline: false,
			expected:  "\n",
		},
		{
			name:      "empty paths slice with noNewline=true returns empty string",
			paths:     []string{},
			noNewline: true,
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildPayload(tt.paths, tt.noNewline)
			if got != tt.expected {
				t.Errorf("BuildPayload() = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestShellEscapePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain path stays unchanged",
			input:    "/Users/you/file.txt",
			expected: "/Users/you/file.txt",
		},
		{
			name:     "space uses single quotes",
			input:    "/Users/you/My File.txt",
			expected: "'/Users/you/My File.txt'",
		},
		{
			name:     "parens use single quotes",
			input:    "/path/report (1).pdf",
			expected: "'/path/report (1).pdf'",
		},
		{
			name:     "dollar uses single quotes",
			input:    "/path/$HOME/file",
			expected: "'/path/$HOME/file'",
		},
		{
			name:     "ampersand uses single quotes",
			input:    "/path/a&b.txt",
			expected: "'/path/a&b.txt'",
		},
		{
			name:     "apostrophe uses POSIX single-quote escaping",
			input:    "/path/it's mine.txt",
			expected: "'/path/it'\\''s mine.txt'",
		},
		{
			name:     "apostrophe and parens use POSIX single-quote escaping",
			input:    "/path/John's Notes (Final).pdf",
			expected: "'/path/John'\\''s Notes (Final).pdf'",
		},
		{
			name:     "apostrophe and dollar use POSIX single-quote escaping",
			input:    "/path/it's $file.txt",
			expected: "'/path/it'\\''s $file.txt'",
		},
		{
			name:     "empty string becomes quoted empty string",
			input:    "",
			expected: "''",
		},
		{
			name:     "embedded newline stays inside quotes",
			input:    "/path/line1\nline2.txt",
			expected: "'/path/line1\nline2.txt'",
		},
		{
			name:     "apostrophe and newline both escape safely",
			input:    "/path/it's\nmine.txt",
			expected: "'/path/it'\\''s\nmine.txt'",
		},
		{
			name:     "both quote types stay shell safe",
			input:    "/path/he said \"it's fine\".txt",
			expected: "'/path/he said \"it'\\''s fine\".txt'",
		},
		{
			name:     "comma is not escaped",
			input:    "/path/file,name.txt",
			expected: "/path/file,name.txt",
		},
		{
			name:     "plus is not escaped",
			input:    "/path/file+name.txt",
			expected: "/path/file+name.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShellEscapePath(tt.input)
			if got != tt.expected {
				t.Errorf("ShellEscapePath() = %q, expected %q", got, tt.expected)
			}
		})
	}
}
