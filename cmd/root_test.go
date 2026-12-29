package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynlmz/cpat/cmd"
	"github.com/ynlmz/cpat/internal/clipboard"
)

func runCmd(t *testing.T, fake *clipboard.Fake, args []string) (stdout string, err error) {
	t.Helper()
	root := cmd.NewRootCommand(fake)
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err = root.Execute()
	return buf.String(), err
}

func TestRootCommand(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		args      []string
		wantErr   bool
		checkOut  func(t *testing.T, out string)
		checkClip func(t *testing.T, clip string)
	}{
		{
			name:    "single file copies absolute path with newline",
			args:    []string{tmpFile},
			wantErr: false,
			checkOut: func(t *testing.T, out string) {
				if !strings.HasSuffix(out, "\n") {
					t.Errorf("output should end with newline, got %q", out)
				}
				if !strings.Contains(out, tmpDir) {
					t.Errorf("output should contain tmpDir %q, got %q", tmpDir, out)
				}
			},
			checkClip: func(t *testing.T, clip string) {
				if !strings.Contains(clip, tmpDir) {
					t.Errorf("clipboard should contain tmpDir %q, got %q", tmpDir, clip)
				}
			},
		},
		{
			name:    "multiple files copies both paths newline separated",
			args:    []string{tmpFile, tmpDir},
			wantErr: false,
			checkClip: func(t *testing.T, clip string) {
				lines := strings.Split(strings.TrimSuffix(clip, "\n"), "\n")
				if len(lines) != 2 {
					t.Errorf("expected 2 paths in clipboard, got %d: %q", len(lines), clip)
				}
			},
		},
		{
			name:    "--quiet suppresses stdout but still copies to clipboard",
			args:    []string{"--quiet", tmpFile},
			wantErr: false,
			checkOut: func(t *testing.T, out string) {
				if out != "" {
					t.Errorf("--quiet should suppress output, got %q", out)
				}
			},
			checkClip: func(t *testing.T, clip string) {
				if !strings.Contains(clip, tmpDir) {
					t.Errorf("clipboard should still be set with --quiet, got %q", clip)
				}
			},
		},
		{
			name:    "--no-newline omits trailing newline",
			args:    []string{"--no-newline", tmpFile},
			wantErr: false,
			checkClip: func(t *testing.T, clip string) {
				if strings.HasSuffix(clip, "\n") {
					t.Errorf("--no-newline should not end with newline, got %q", clip)
				}
			},
		},
		{
			name:    "--relative returns path relative to cwd",
			args:    []string{"--relative", tmpFile},
			wantErr: false,
			checkClip: func(t *testing.T, clip string) {
				if clip == "" {
					t.Error("clipboard should not be empty with --relative")
				}
			},
		},
		{
			name:    "short flag -r for --relative",
			args:    []string{"-r", tmpFile},
			wantErr: false,
			checkClip: func(t *testing.T, clip string) {
				if clip == "" {
					t.Error("clipboard should not be empty with -r")
				}
			},
		},
		{
			name:    "short flag -q for --quiet",
			args:    []string{"-q", tmpFile},
			wantErr: false,
			checkOut: func(t *testing.T, out string) {
				if out != "" {
					t.Errorf("-q should suppress output, got %q", out)
				}
			},
		},
		{
			name:    "empty string arg returns error",
			args:    []string{""},
			wantErr: true,
		},
		{
			name:    "tilde arg returns error",
			args:    []string{"~/something"},
			wantErr: true,
		},
		{
			name:    "no args returns error (cobra MinimumNArgs)",
			args:    []string{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &clipboard.Fake{}
			out, err := runCmd(t, fake, tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if tt.checkOut != nil {
				tt.checkOut(t, out)
			}
			if tt.checkClip != nil {
				tt.checkClip(t, fake.Written)
			}
		})
	}
}

func TestOutputModes(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const file = "a b's"
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"-draft", "completion", "~backup"} {
		if err := os.WriteFile(name, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args       []string
		want, clip string
		fail       bool
	}{
		{[]string{"-r", "--raw", file}, file + "\n", file + "\n", false},
		{[]string{"--stdout", "-r", "--raw", "--no-newline", file}, file, "", false},
		{[]string{"--stdout", "-q", file}, "", "", true},
		{[]string{"-r", "--", "-draft"}, "-draft\n", "-draft\n", false},
		{[]string{"-r", "./completion"}, "completion\n", "completion\n", false},
		{[]string{"-r", "--raw", "~backup"}, "~backup\n", "~backup\n", false},
		{[]string{file, "missing"}, "", "", true},
		{[]string{"completion", "invalid"}, "", "", true},
	} {
		fake := &clipboard.Fake{}
		out, err := runCmd(t, fake, tc.args)
		if (err != nil) != tc.fail || out != tc.want || fake.Written != tc.clip {
			t.Errorf("%v: stdout %q, clipboard %q, error %v", tc.args, out, fake.Written, err)
		}
	}
}

func TestClipboardError(t *testing.T) {
	fake := &clipboard.Fake{Err: os.ErrPermission}
	if out, err := runCmd(t, fake, []string{"."}); err == nil || out != "" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if out, err := runCmd(t, fake, []string{"--stdout", "-r", "."}); err != nil || out != ".\n" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		out, err := runCmd(t, &clipboard.Fake{}, []string{"completion", shell})
		if err != nil || !strings.Contains(out, "cpat") {
			t.Errorf("%s completion: %v", shell, err)
		}
	}
}
