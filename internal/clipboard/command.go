package clipboard

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// run passes text only via stdin. A clipboard owner may fork and keep its
// stdout/stderr open until the next copy. Capturing those pipes would block
// Wait even after the launcher itself had exited successfully.
func run(ctx context.Context, text, tool string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, tool, args...)
	c.Stdin = strings.NewReader(text)
	c.WaitDelay = time.Second
	if err := c.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return fmt.Errorf("%s failed: %w (use --stdout to skip the clipboard)", filepath.Base(tool), err)
	}
	return nil
}
