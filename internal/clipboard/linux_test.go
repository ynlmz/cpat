//go:build linux

package clipboard

import (
	"strings"
	"testing"
)

func TestDetectClipboardTool_NoDisplay_NoTools_ReturnsError(t *testing.T) {
	// Unset display vars and ensure no wl-copy/xclip/xsel in PATH
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	// We can't guarantee tools are absent on the test machine,
	// but we can verify the error message when they're not found.
	// If tools ARE present, this test is skipped gracefully.
	_, _, err := detectClipboardTool()
	if err == nil {
		// Tools are available in the test environment — skip
		t.Skip("clipboard tools found in PATH; skipping no-tool error test")
	}
	if !strings.Contains(err.Error(), "xclip") {
		t.Errorf("error should mention xclip, got: %v", err)
	}
	if !strings.Contains(err.Error(), "wl-clipboard") {
		t.Errorf("error should mention wl-clipboard, got: %v", err)
	}
}

func TestLinux_ImplementsWriter(t *testing.T) {
	var _ Writer = &Linux{}
}
