package meeting

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	daySeconds = 24 * 60 * 60
	maxPieces  = 100
)

type Line struct {
	At    int
	Clock string
	Text  string
}

var lineRe = regexp.MustCompile(`^\[(\d\d:\d\d:\d\d)\] ?(.*)$`)

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func clockSeconds(s string) (int, bool) {
	if len(s) != 8 || s[2] != ':' || s[5] != ':' {
		return 0, false
	}
	n := [3]int{}
	for i := range n {
		a, b := s[i*3], s[i*3+1]
		if a < '0' || a > '9' || b < '0' || b > '9' {
			return 0, false
		}
		n[i] = int(a-'0')*10 + int(b-'0')
	}
	if n[0] > 23 || n[1] > 59 || n[2] > 59 {
		return 0, false
	}
	return n[0]*3600 + n[1]*60 + n[2], true
}

func Clock(sec int) string {
	sec = ((sec % daySeconds) + daySeconds) % daySeconds
	return fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60)
}

func after(clock, base int) int {
	if clock < base-daySeconds/2 {
		return clock + daySeconds
	}
	return clock
}

func textRows(text string) []string {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n")
}

func ReadLines(text string, start int) []Line {
	var out []Line
	day, last, based := 0, start, start >= 0
	for _, raw := range textRows(text) {
		m := lineRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil {
			continue
		}
		sec, ok := clockSeconds(m[1])
		said := oneLine(m[2])
		if !ok || said == "" {
			continue
		}
		if based && sec+day < last-daySeconds/2 {
			day += daySeconds
		}
		at := sec + day
		if len(out) > 0 && at < last {
			at = last
		}
		last, based = at, true
		out = append(out, Line{At: at, Clock: m[1], Text: said})
	}
	return out
}

func Body(lines []Line) string {
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("[" + l.Clock + "] " + l.Text)
	}
	return b.String()
}

const (
	latinRate    = 39
	cyrillicRate = 42
	otherRate    = 100
)

type Rate struct {
	Num int
	Den int
}

func RateOf(text string) Rate {
	var r Rate
	for _, c := range text {
		if !unicode.IsLetter(c) {
			continue
		}
		r.Den++
		switch {
		case unicode.Is(unicode.Latin, c):
			r.Num += latinRate
		case unicode.Is(unicode.Cyrillic, c):
			r.Num += cyrillicRate
		default:
			r.Num += otherRate
		}
	}
	if r.Den == 0 {
		return Rate{Num: latinRate, Den: 1}
	}
	return r
}

func (r Rate) Tokens(chars int) int {
	den := 100 * r.Den
	return (chars*r.Num + den - 1) / den
}

type Counter func(text string) (int, error)

func Estimate(lines []Line) Counter {
	rate := RateOf(Body(lines))
	return func(text string) (int, error) {
		return rate.Tokens(utf8.RuneCountInString(text)), nil
	}
}

func Choose(lines []Line, count Counter, least int) ([][]Line, error) {
	if least < 1 {
		least = 1
	}
	for n := least; n <= len(lines) && n <= maxPieces; n++ {
		parts := Cut(lines, n)
		fits := true
		for _, p := range parts {
			got, err := count(Body(p))
			if err != nil {
				return nil, err
			}
			if got > PieceTokens {
				fits = false
				break
			}
		}
		if fits {
			return parts, nil
		}
	}
	return nil, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func Cut(lines []Line, n int) [][]Line {
	if n > len(lines) {
		n = len(lines)
	}
	if n < 1 {
		return nil
	}
	starts, total := make([]int, len(lines)), 0
	for i, l := range lines {
		starts[i] = total
		total += utf8.RuneCountInString(l.Clock) + utf8.RuneCountInString(l.Text) + 4
	}
	total--
	edges := []int{0}
	for i := 1; i < n; i++ {
		even := total * i
		best, bestPause, bestFar, bestNear := -1, 0, 0, false
		for k := edges[len(edges)-1] + 1; k <= len(lines)-(n-i); k++ {
			far := abs(starts[k]*n - even)
			near := far*100 <= total*15
			pause := lines[k].At - lines[k-1].At
			better := best < 0
			switch {
			case better:
			case near != bestNear:
				better = near
			case near && pause != bestPause:
				better = pause > bestPause
			default:
				better = far < bestFar
			}
			if better {
				best, bestPause, bestFar, bestNear = k, pause, far, near
			}
		}
		edges = append(edges, best)
	}
	edges = append(edges, len(lines))
	parts := make([][]Line, 0, n)
	for i := 0; i+1 < len(edges); i++ {
		parts = append(parts, lines[edges[i]:edges[i+1]])
	}
	return parts
}
