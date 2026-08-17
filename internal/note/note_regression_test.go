package note_test

import (
	"errors"
	"testing"

	"example.com/errskip/internal/note"
)

// TestNoteRegressionEmptyMsg covers the bug where wrapping with an empty
// comment message swallowed the original error and returned nil.
func TestNoteRegressionEmptyMsg(t *testing.T) {
	base := errors.New("boom")

	// Empty message must pass the original error through unchanged.
	got := note.Note(base, "")
	if got == nil {
		t.Fatalf("empty message swallowed the error: got nil, want %v", base)
	}
	if !errors.Is(got, base) {
		t.Fatalf("empty message lost the original error: got %v, want %v", got, base)
	}

	// Empty message with a nil error must stay nil.
	if got := note.Note(nil, ""); got != nil {
		t.Fatalf("empty message with nil error: got %v, want nil", got)
	}
}

func TestNoteWrap(t *testing.T) {
	base := errors.New("boom")

	// Non-empty message wraps and stays unwrappable to the original.
	got := note.Note(base, "context")
	if got == nil {
		t.Fatalf("wrapping non-nil error returned nil")
	}
	if !errors.Is(got, base) {
		t.Fatalf("wrapped error lost the original: got %v", got)
	}

	// Wrapping a nil error stays nil regardless of the message.
	if got := note.Note(nil, "context"); got != nil {
		t.Fatalf("wrapping nil error: got %v, want nil", got)
	}
}
