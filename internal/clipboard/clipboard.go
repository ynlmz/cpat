package clipboard

// Writer is the interface for writing text to the system clipboard.
// Implementations are platform-specific (darwin, linux).
type Writer interface {
	Write(text string) error
}
