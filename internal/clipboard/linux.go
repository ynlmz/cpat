//go:build linux

package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Linux implements Writer by auto-detecting the available clipboard tool.
// Detection order: wl-copy (Wayland) → xclip (X11) → xsel (X11).
type Linux struct{}

// Write detects the available clipboard tool and pipes text to it.
func (l *Linux) Write(text string) error {
	cmd, args, err := detectClipboardTool()
	if err != nil {
		return err
	}
	c := exec.Command(cmd, args...)
	c.Stdin = strings.NewReader(text)
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s failed: %w\noutput: %s", cmd, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// New returns the platform clipboard writer for linux.
func New() Writer {
	return &Linux{}
}

// detectClipboardTool returns the command path and args to use for clipboard write.
// Detection order: wl-copy (Wayland first) → xclip → xsel.
// Falls back to wl-copy without WAYLAND_DISPLAY check as some setups omit the env var.
func detectClipboardTool() (string, []string, error) {
	// Wayland first: check WAYLAND_DISPLAY env
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if path, err := exec.LookPath("wl-copy"); err == nil {
			return path, nil, nil
		}
	}

	// X11: check DISPLAY env
	if os.Getenv("DISPLAY") != "" {
		if path, err := exec.LookPath("xclip"); err == nil {
			return path, []string{"-selection", "clipboard"}, nil
		}
		if path, err := exec.LookPath("xsel"); err == nil {
			return path, []string{"--clipboard", "--input"}, nil
		}
	}

	// Last resort: try wl-copy even without WAYLAND_DISPLAY
	// (some Wayland setups don't export it)
	if path, err := exec.LookPath("wl-copy"); err == nil {
		return path, nil, nil
	}

	return "", nil, errors.New(
		"no clipboard tool found\n" +
			"  Linux X11:     sudo apt install xclip\n" +
			"  Linux Wayland: sudo apt install wl-clipboard\n" +
			"  (Ensure DISPLAY or WAYLAND_DISPLAY is set)",
	)
}
