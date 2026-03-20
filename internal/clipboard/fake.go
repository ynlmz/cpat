package clipboard

// Fake is a test double for Writer that captures written content.
// Use in tests to assert what was written to the clipboard
// without invoking any real system commands.
type Fake struct {
	Written string
	// Err, if non-nil, is returned by Write instead of recording the text.
	Err error
}

// Write captures text into f.Written, or returns f.Err if set.
func (f *Fake) Write(text string) error {
	if f.Err != nil {
		return f.Err
	}
	f.Written = text
	return nil
}
