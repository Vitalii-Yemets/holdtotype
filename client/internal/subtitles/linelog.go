package subtitles

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func LineLog(text string, live bool) string {
	if live {
		return fmt.Sprintf("subtitles: line %q", text)
	}
	return fmt.Sprintf("subtitles: line of %d characters, %d words", utf8.RuneCountInString(text), len(strings.Fields(text)))
}
