package clipboard

import "context"

// Darwin writes to the macOS pasteboard.
type Darwin struct{}

func (d *Darwin) Write(text string) error {
	return run(context.Background(), text, "pbcopy")
}

// New returns the clipboard writer for macOS.
func New() Writer { return &Darwin{} }
