//go:build darwin

package clipboard

import (
	"fmt"
	"os/exec"
	"strings"
)

// Darwin implements Writer using macOS pbcopy.
type Darwin struct{}

// Write pipes text to pbcopy, placing it on the macOS clipboard.
func (d *Darwin) Write(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pbcopy failed: %w", err)
	}
	return nil
}

// New returns the platform clipboard writer for darwin (pbcopy).
func New() Writer {
	return &Darwin{}
}
