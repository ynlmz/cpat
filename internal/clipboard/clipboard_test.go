package clipboard_test

import (
	"errors"
	"testing"

	"github.com/ynlmz/cpat/internal/clipboard"
)

func TestFakeWriter_CapturesText(t *testing.T) {
	f := &clipboard.Fake{}
	input := "/Users/you/Desktop/file.txt\n"
	if err := f.Write(input); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.Written != input {
		t.Errorf("Written = %q; want %q", f.Written, input)
	}
}

func TestFakeWriter_ReturnsInjectedError(t *testing.T) {
	want := errors.New("clipboard unavailable")
	f := &clipboard.Fake{Err: want}
	err := f.Write("some text")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, want) {
		t.Errorf("err = %v; want %v", err, want)
	}
	if f.Written != "" {
		t.Errorf("Written should be empty on error, got %q", f.Written)
	}
}

func TestFakeWriter_ImplementsWriter(t *testing.T) {
	// Compile-time check that *Fake satisfies Writer interface.
	var _ clipboard.Writer = &clipboard.Fake{}
}
