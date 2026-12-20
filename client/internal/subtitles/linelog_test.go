package subtitles

import (
	"fmt"
	"strings"
	"testing"
)

func TestLineLogHoldsNoWordsWithoutLive(t *testing.T) {
	text := `Manuel said "hello" и Райан ответил «да»`
	got := LineLog(text, false)
	for _, w := range strings.Fields(text) {
		if strings.Contains(got, w) {
			t.Fatalf("%q holds the word %q", got, w)
		}
	}
	for _, w := range []string{"Manuel", "hello", "Райан", "да", `"`, "«"} {
		if strings.Contains(got, w) {
			t.Fatalf("%q holds %q", got, w)
		}
	}
	if want := "subtitles: line of 40 characters, 7 words"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLineLogKeepsTheTextWithLive(t *testing.T) {
	text := `Manuel said "hello" и Райан ответил «да»`
	if got, want := LineLog(text, true), fmt.Sprintf("subtitles: line %q", text); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
