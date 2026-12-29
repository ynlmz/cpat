package clipboard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func stub(t *testing.T, dir, tool string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(dir, tool), []byte("#!/bin/sh\nset -eu\nprintf '%s' \"$*\" > \"$OUTPUT.args\"\n/bin/cat > \"$OUTPUT\"\n"), 0700)
	if err != nil {
		t.Fatal(err)
	}
}

func checkCopy(t *testing.T, args string) {
	t.Helper()
	output := filepath.Join(t.TempDir(), "copy")
	t.Setenv("OUTPUT", output)
	const payload = "  İstanbul's file\n$HOME\n"
	if err := New().Write(payload); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]string{output: payload, output + ".args": args} {
		b, err := os.ReadFile(f)
		if err != nil || string(b) != want {
			t.Fatalf("%s: got %q, %v; want %q", f, b, err, want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	if run(t.Context(), "", "/usr/bin/false") == nil {
		t.Fatal("missing error")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	err := run(ctx, "", "/bin/sleep", "10")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}
