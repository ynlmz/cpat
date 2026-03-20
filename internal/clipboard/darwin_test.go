//go:build darwin

package clipboard

import (
	"os/exec"
	"strings"
	"testing"
)

// TestDarwinWrite_Integration writes a sentinel value to the clipboard
// via Darwin.Write and reads it back with pbpaste to verify round-trip.
// This test modifies the system clipboard.
func TestDarwinWrite_Integration(t *testing.T) {
	sentinel := "cpat_darwin_test_sentinel_12345"
	d := &Darwin{}
	if err := d.Write(sentinel); err != nil {
		t.Fatalf("Darwin.Write failed: %v", err)
	}
	out, err := exec.Command("pbpaste").Output()
	if err != nil {
		t.Fatalf("pbpaste failed: %v", err)
	}
	got := strings.TrimRight(string(out), "\n")
	if got != sentinel {
		t.Errorf("clipboard = %q; want %q", got, sentinel)
	}
}

// TestDarwinWrite_ImplementsWriter is a compile-time check.
func TestDarwinWrite_ImplementsWriter(t *testing.T) {
	var _ Writer = &Darwin{}
}
