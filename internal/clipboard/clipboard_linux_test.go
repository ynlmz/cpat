package clipboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLinuxClipboard(t *testing.T) {
	for _, tc := range []struct{ name, wayland, x11, tools, want, args string }{
		{"prefer wayland", "wl", ":1", "xsel xclip wl-copy", "wl-copy", ""},
		{"x11 fallback", "wl", ":1", "xclip xsel", "xclip", "-selection clipboard"},
		{"xsel", "", "x", "wl-copy xsel", "xsel", "--clipboard --input"},
		{"headless", "", "", "xclip", "", ""},
		{"no tools", "wl", ":1", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("WAYLAND_DISPLAY", tc.wayland)
			t.Setenv("WAYLAND_SOCKET", "")
			t.Setenv("XDG_RUNTIME_DIR", "")
			t.Setenv("DISPLAY", tc.x11)
			for _, tool := range strings.Fields(tc.tools) {
				stub(t, dir, tool)
			}
			name, _, err := detectClipboardTool()
			if tc.want == "" {
				if err == nil || !strings.Contains(err.Error(), "--stdout") {
					t.Fatalf("headless: %v", err)
				}
				return
			}
			if err != nil || filepath.Base(name) != tc.want {
				t.Fatalf("%v %v", name, err)
			}
			checkCopy(t, tc.args)
		})
	}
}

func TestForkingOwnerDoesNotBlock(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if err := os.WriteFile(filepath.Join(dir, "wl-copy"), []byte("#!/bin/sh\n/bin/cat >/dev/null\n/bin/sleep 4 &\n"), 0700); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := New().Write("test"); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("waited for the clipboard owner")
	}
}
