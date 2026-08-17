package note_test

import (
	"errors"
	"testing"
	"example.com/errskip/internal/note"
)

func TestEmptyMsgKeepsErr(t *testing.T) {
	base := errors.New("boom")
	got := note.Note(base, "")
	if !errors.Is(got, base) {
		t.Fatalf("got %v", got)
	}
}
