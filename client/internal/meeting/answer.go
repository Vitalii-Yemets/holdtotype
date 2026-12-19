package meeting

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	nearSeconds = 10
	restShare   = 75
	restSeconds = 180
	loopTail    = 240
	loopPeriod  = 40
	halfDay     = daySeconds / 2
)

type Topic struct {
	Name string
	Text string
	At   int
}

type Item struct {
	Text string
	At   int
}

type Task struct {
	Text string
	Who  string
	When string
	At   int
}

func (t Task) By() string {
	switch {
	case t.Who == "":
		return t.When
	case t.When == "":
		return t.Who
	}
	return t.Who + " · " + t.When
}

type Summary struct {
	Title   string
	Brief   string
	Lang    string
	By      string
	Topics  []Topic
	Decided []Item
	Todo    []Task
	Open    []Item
}

func (s Summary) Empty() bool {
	return s.Brief == "" && s.Items() == 0
}

func (s Summary) Items() int {
	return len(s.Topics) + len(s.Decided) + len(s.Todo) + len(s.Open)
}

type moves struct {
	moved int
	lost  int
}

type rawEntry struct {
	Name string
	Text string
	What string
	Who  string
	When string
	At   string
}

func rawString(v any) string {
	s, _ := v.(string)
	return oneLine(s)
}

func rawList(v any) []rawEntry {
	list, _ := v.([]any)
	var out []rawEntry
	for _, x := range list {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, rawEntry{
			Name: rawString(m["name"]), Text: rawString(m["text"]), What: rawString(m["what"]),
			Who: rawString(m["who"]), When: rawString(m["when"]), At: rawString(m["at"]),
		})
	}
	return out
}

func jsonPart(raw string) string {
	if i := strings.LastIndex(raw, "</think>"); i >= 0 {
		raw = raw[i+len("</think>"):]
	}
	a, b := strings.IndexByte(raw, '{'), strings.LastIndexByte(raw, '}')
	if a < 0 || b < a {
		return ""
	}
	return raw[a : b+1]
}

func sameKey(s string) string {
	return strings.TrimRight(strings.ToLower(s), ".")
}

type timeline struct {
	lines []Line
	known map[string]int
}

func newTimeline(lines []Line) timeline {
	t := timeline{lines: lines, known: make(map[string]int, len(lines))}
	for _, l := range lines {
		if _, ok := t.known[l.Clock]; !ok {
			t.known[l.Clock] = l.At
		}
	}
	return t
}

func (t timeline) place(at string, m *moves) int {
	if sec, ok := t.known[at]; ok {
		return sec
	}
	clock, ok := clockSeconds(at)
	if ok {
		best, far := -1, nearSeconds+1
		for _, l := range t.lines {
			d := abs((((l.At-clock+halfDay)%daySeconds)+daySeconds)%daySeconds - halfDay)
			if d < far {
				best, far = l.At, d
			}
		}
		if best >= 0 {
			m.moved++
			return best
		}
	}
	m.lost++
	return -1
}

func cutList[T any](list []T, most int) []T {
	if len(list) > most {
		return list[:most]
	}
	return list
}

func byTime[T any](list []T, at func(T) int) []T {
	type keyed struct {
		key int
		x   T
	}
	last := -1
	rows := make([]keyed, len(list))
	for i, x := range list {
		if a := at(x); a >= 0 {
			last = a
		}
		rows[i] = keyed{last, x}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].key < rows[j].key })
	for i, r := range rows {
		list[i] = r.x
	}
	return list
}

func (s *Summary) sort() {
	s.Topics = byTime(s.Topics, func(x Topic) int { return x.At })
	s.Decided = byTime(s.Decided, func(x Item) int { return x.At })
	s.Todo = byTime(s.Todo, func(x Task) int { return x.At })
	s.Open = byTime(s.Open, func(x Item) int { return x.At })
}

func check(raw string, lines []Line) (Summary, moves, bool) {
	var a map[string]any
	var m moves
	if json.Unmarshal([]byte(jsonPart(raw)), &a) != nil || a == nil {
		return Summary{}, m, false
	}
	t := newTimeline(lines)
	s := Summary{Title: rawString(a["title"]), Brief: rawString(a["brief"])}
	seen := map[string]bool{}
	fresh := func(text string) bool {
		k := sameKey(text)
		if text == "" || seen[k] {
			return false
		}
		seen[k] = true
		return true
	}
	for _, x := range rawList(a["topics"]) {
		if x.Text != "" {
			s.Topics = append(s.Topics, Topic{Name: x.Name, Text: x.Text, At: t.place(x.At, &m)})
		}
	}
	for _, x := range rawList(a["decided"]) {
		if fresh(x.Text) {
			s.Decided = append(s.Decided, Item{Text: x.Text, At: t.place(x.At, &m)})
		}
	}
	for _, x := range rawList(a["todo"]) {
		if !fresh(x.What) {
			continue
		}
		if _, ok := t.known[strings.Trim(x.When, "[]")]; ok {
			x.When = ""
		}
		s.Todo = append(s.Todo, Task{Text: x.What, Who: x.Who, When: x.When, At: t.place(x.At, &m)})
	}
	for _, x := range rawList(a["open"]) {
		if fresh(x.Text) {
			s.Open = append(s.Open, Item{Text: x.Text, At: t.place(x.At, &m)})
		}
	}
	s.Topics = cutList(s.Topics, maxTopics)
	s.Decided = cutList(s.Decided, maxDecided)
	s.Todo = cutList(s.Todo, maxTodo)
	s.Open = cutList(s.Open, maxOpen)
	s.sort()
	return s, m, !s.Empty()
}

func checkJoin(raw string) (Summary, bool) {
	var a map[string]any
	if json.Unmarshal([]byte(jsonPart(raw)), &a) != nil || a == nil {
		return Summary{}, false
	}
	s := Summary{Title: rawString(a["title"]), Brief: rawString(a["brief"])}
	return s, s.Title != "" || s.Brief != ""
}

func joinParts(parts []Summary) Summary {
	var out Summary
	var briefs []string
	seen := map[string]bool{}
	fresh := func(text string) bool {
		k := sameKey(text)
		if seen[k] {
			return false
		}
		seen[k] = true
		return true
	}
	for _, p := range parts {
		if p.Brief != "" {
			briefs = append(briefs, p.Brief)
		}
		out.Topics = append(out.Topics, p.Topics...)
	}
	for _, p := range parts {
		for _, x := range p.Decided {
			if fresh(x.Text) {
				out.Decided = append(out.Decided, x)
			}
		}
	}
	for _, p := range parts {
		for _, x := range p.Todo {
			if fresh(x.Text) {
				out.Todo = append(out.Todo, x)
			}
		}
	}
	for _, p := range parts {
		for _, x := range p.Open {
			if fresh(x.Text) {
				out.Open = append(out.Open, x)
			}
		}
	}
	out.Brief = strings.Join(briefs, " ")
	out.sort()
	return out
}

func minutesOf(parts []Summary) string {
	var out []string
	for i, p := range parts {
		rows := []string{"Part " + strconv.Itoa(i+1)}
		if !Unusable(p.Title) {
			rows = append(rows, p.Title)
		}
		if p.Brief != "" {
			rows = append(rows, p.Brief)
		}
		var names []string
		for _, t := range p.Topics {
			if t.Name != "" {
				names = append(names, t.Name)
			}
		}
		rows = append(rows, "Topics: "+strings.Join(names, "; "))
		out = append(out, strings.Join(rows, "\n"))
	}
	return strings.Join(out, "\n\n")
}

var wordEdge = regexp.MustCompile(`^[^\p{L}\p{N}_]+|[^\p{L}\p{N}_]+$`)

func Unusable(title string) bool {
	count, total, top := map[string]int{}, 0, 0
	for _, w := range strings.Fields(strings.ToLower(title)) {
		w = wordEdge.ReplaceAllString(w, "")
		if w == "" {
			continue
		}
		total++
		count[w]++
		if count[w] > top {
			top = count[w]
		}
	}
	return total == 0 || (top >= 3 && top*2 > total)
}

func looping(text string) bool {
	tail := make([]rune, loopTail)
	i, rest := loopTail, text
	for i > 0 && rest != "" {
		r, size := utf8.DecodeLastRuneInString(rest)
		rest = rest[:len(rest)-size]
		i--
		tail[i] = r
	}
	if i > 0 {
		return false
	}
	blank := true
	for _, r := range tail {
		if !unicode.IsSpace(r) {
			blank = false
			break
		}
	}
	if blank {
		return true
	}
	for p := 1; p <= loopPeriod; p++ {
		same := true
		for k := p; k < loopTail; k++ {
			if tail[k] != tail[k-p] {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	return false
}

func restOf(lines []Line, s Summary) []Line {
	last := -1
	for _, t := range s.Topics {
		if t.At > last {
			last = t.At
		}
	}
	if last < 0 || len(lines) == 0 {
		return nil
	}
	first, end := lines[0].At, lines[len(lines)-1].At
	if (last-first)*100 >= restShare*(end-first) {
		return nil
	}
	for i, l := range lines {
		if l.At != last {
			continue
		}
		if i+1 >= len(lines) || end-lines[i+1].At < restSeconds {
			return nil
		}
		return lines[i+1:]
	}
	return nil
}

const restEnd = `"decided"`

func topicsOnly(raw string) string {
	head, _, found := strings.Cut(raw, restEnd)
	if !found {
		return raw
	}
	return strings.TrimRight(strings.TrimRight(head, " \t\r\n"), ",") + "}"
}

func addTopics(s Summary, more []Topic) (Summary, int) {
	names := map[string]bool{}
	for _, t := range s.Topics {
		names[sameKey(t.Name)] = true
	}
	topics := append([]Topic(nil), s.Topics...)
	added := 0
	for _, t := range more {
		k := sameKey(t.Name)
		if k != "" && names[k] {
			continue
		}
		names[k] = true
		topics = append(topics, t)
		added++
	}
	s.Topics = byTime(topics, func(x Topic) int { return x.At })
	return s, added
}
