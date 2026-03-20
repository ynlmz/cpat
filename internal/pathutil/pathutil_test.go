package pathutil

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveArgs(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name        string
		args        []string
		relativeBase string
		wantErr     bool
		errContains string
		validate    func(t *testing.T, got []string, tempDir string)
	}{
		{
			name:        "single valid absolute arg returns unchanged",
			args:        []string{"/absolute/path"},
			relativeBase: "",
			wantErr:     false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 1 {
					t.Fatalf("expected 1 result, got %d", len(got))
				}
				abs, _ := filepath.Abs("/absolute/path")
				if got[0] != abs {
					t.Errorf("expected %s, got %s", abs, got[0])
				}
			},
		},
		{
			name:        "single valid relative arg returns cwd-based absolute",
			args:        []string{"."},
			relativeBase: "",
			wantErr:     false,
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
			name:        "multiple valid args returns multiple paths in order",
			args:        []string{"/path/one", "/path/two"},
			relativeBase: "",
			wantErr:     false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 2 {
					t.Fatalf("expected 2 results, got %d", len(got))
				}
				one, _ := filepath.Abs("/path/one")
				two, _ := filepath.Abs("/path/two")
				if got[0] != one || got[1] != two {
					t.Errorf("expected [%s, %s], got [%s, %s]", one, two, got[0], got[1])
				}
			},
		},
		{
			name:        "empty string arg returns error containing empty",
			args:        []string{""},
			relativeBase: "",
			wantErr:     true,
			errContains: "empty",
		},
		{
			name:        "tilde arg returns error containing tilde",
			args:        []string{"~/something"},
			relativeBase: "",
			wantErr:     true,
			errContains: "tilde",
		},
		{
			name:        "relativeBase set returns relative path",
			args:        []string{tempDir + "/subdir"},
			relativeBase: tempDir,
			wantErr:     false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 1 {
					t.Fatalf("expected 1 result, got %d", len(got))
				}
				if got[0] != "subdir" {
					t.Errorf("expected 'subdir', got %s", got[0])
				}
			},
		},
		{
			name:        "relativeBase set with multiple args returns multiple relative paths",
			args:        []string{tempDir + "/dir1", tempDir + "/dir2"},
			relativeBase: tempDir,
			wantErr:     false,
			validate: func(t *testing.T, got []string, tempDir string) {
				if len(got) != 2 {
					t.Fatalf("expected 2 results, got %d", len(got))
				}
				if got[0] != "dir1" || got[1] != "dir2" {
					t.Errorf("expected [dir1, dir2], got [%s, %s]", got[0], got[1])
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
		name       string
		paths      []string
		noNewline  bool
		expected   string
	}{
		{
			name:      "single path with noNewline=false ends with newline",
			paths:     []string{"/path/one"},
			noNewline: false,
			expected:  "/path/one\n",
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
