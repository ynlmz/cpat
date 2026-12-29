package clipboard

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

// Linux uses the clipboard provider for the current graphical session.
type Linux struct{}

func (l *Linux) Write(text string) error {
	tool, args, err := detectClipboardTool()
	if err != nil {
		return err
	}
	return run(context.Background(), text, tool, args...)
}

// New returns the clipboard writer for Linux.
func New() Writer { return &Linux{} }

func detectClipboardTool() (string, []string, error) {
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("WAYLAND_SOCKET") != "" {
		if path, err := exec.LookPath("wl-copy"); err == nil {
			return path, nil, nil
		}
	}
	if os.Getenv("DISPLAY") != "" {
		if path, err := exec.LookPath("xclip"); err == nil {
			return path, []string{"-selection", "clipboard"}, nil
		}
		if path, err := exec.LookPath("xsel"); err == nil {
			return path, []string{"--clipboard", "--input"}, nil
		}
	}
	// Compositors can use the default Wayland socket without setting DISPLAY.
	if os.Getenv("XDG_RUNTIME_DIR") != "" {
		if path, err := exec.LookPath("wl-copy"); err == nil {
			return path, nil, nil
		}
	}
	return "", nil, errors.New("no clipboard available: install wl-clipboard (Wayland) or xclip/xsel (X11) in a graphical session, or use --stdout over SSH")
}
