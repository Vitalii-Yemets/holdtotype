package meeting

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type cutPart struct {
	Line   int    `json:"line"`
	First  string `json:"first"`
	Last   string `json:"last"`
	Lines  int    `json:"lines"`
	Chars  int    `json:"chars"`
	Tokens int    `json:"tokens"`
}

type expectedFile struct {
	Languages       map[string]string `json:"languages"`
	Limits          map[string]int    `json:"limits"`
	Context         int               `json:"context"`
	Answer          int               `json:"answer"`
	Extra           int               `json:"extra"`
	Piece           int               `json:"piece"`
	Instruction     map[string]string `json:"instruction"`
	JoinInstruction map[string]string `json:"join_instruction"`
	JoinSchema      json.RawMessage   `json:"join_schema"`
	AtWithHours     struct {
		Hours []string        `json:"hours"`
		At    json.RawMessage `json:"at"`
	} `json:"at_with_hours"`
	Request     json.RawMessage `json:"request"`
	JoinRequest json.RawMessage `json:"join_request"`
	JoinParts   []struct {
		Title  string `json:"title"`
		Brief  string `json:"brief"`
		Topics []struct {
			Name string `json:"name"`
		} `json:"topics"`
	} `json:"join_parts"`
	Cuts []struct {
		Text   string    `json:"text"`
		Pieces int       `json:"pieces"`
		Chars  int       `json:"chars"`
		Tokens int       `json:"tokens"`
		Parts  []cutPart `json:"parts"`
	} `json:"cuts"`
	Shapes map[string]struct {
		Rate  []int  `json:"rate"`
		Lines string `json:"lines"`
	} `json:"shapes"`
}

func expected(t *testing.T) expectedFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var e expectedFile
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func same(t *testing.T, what string, got any, want json.RawMessage) {
	t.Helper()
	g, err := plainJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	var a, b bytes.Buffer
	if err := json.Compact(&a, g); err != nil {
		t.Fatal(err)
	}
	if err := json.Compact(&b, want); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Fatalf("%s\n got %s\nwant %s", what, a.String(), b.String())
	}
}

func TestTheNumbersAndTheInstructionsAreThoseOfTheMeasurements(t *testing.T) {
	e := expected(t)
	if e.Context != ContextTokens || e.Answer != AnswerTokens || e.Extra != ExtraTokens || e.Piece != PieceTokens {
		t.Fatalf("sizes %d %d %d %d", e.Context, e.Answer, e.Extra, e.Piece)
	}
	want := map[string]int{"topics": maxTopics, "decided": maxDecided, "todo": maxTodo, "open": maxOpen}
	if !reflect.DeepEqual(e.Limits, want) {
		t.Fatalf("limits %v", e.Limits)
	}
	if !reflect.DeepEqual(e.Languages, languageNames) {
		t.Fatalf("languages %v", e.Languages)
	}
	for lang := range languageNames {
		if Instruction(lang) != e.Instruction[lang] {
			t.Errorf("instruction %s differs", lang)
		}
		if JoinInstruction(lang) != e.JoinInstruction[lang] {
			t.Errorf("joining instruction %s differs", lang)
		}
		if _, ok := fileHeadings[lang]; !ok {
			t.Errorf("no headings for %s", lang)
		}
	}
}

func TestTheRequestIsTheMeasuredOneToTheByte(t *testing.T) {
	e := expected(t)
	lines := ReadLines("[10:00:00] Hello.\n[10:00:05] Bye.", -1)
	same(t, "request", partQuestion("ru", lines, 0).engineRequest(), e.Request)
	var parts []Summary
	for _, p := range e.JoinParts {
		s := Summary{Title: p.Title, Brief: p.Brief}
		for _, x := range p.Topics {
			s.Topics = append(s.Topics, Topic{Name: x.Name, At: -1})
		}
		parts = append(parts, s)
	}
	same(t, "joining request", joinQuestion("ru", parts, 0).engineRequest(), e.JoinRequest)
	same(t, "joining schema", joinSchema(), e.JoinSchema)
	same(t, "hours", timeSchema(ReadLines("[11:59:58] a\n[12:00:01] b\n[12:30:00] c", -1)), e.AtWithHours.At)
}

func TestTheRequestToAServer(t *testing.T) {
	q := partQuestion("en", ReadLines("[10:00:00] Hello.", -1), 0.3)
	for _, plain := range []bool{false, true} {
		raw, err := plainJSON(q.serverRequest("m", plain))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		for _, own := range []string{"return_progress", "cache_prompt", "chat_template_kwargs"} {
			if strings.Contains(text, own) {
				t.Errorf("the request to a server has %s", own)
			}
		}
		if strings.Contains(text, "response_format") == plain {
			t.Errorf("plain %v: %s", plain, text)
		}
		if strings.Contains(text, "Answer with one JSON object") != plain {
			t.Errorf("plain %v: the skeleton is in the wrong place", plain)
		}
	}
	for _, s := range []string{instructionSkeleton, joinSkeleton} {
		var v map[string]any
		if json.Unmarshal([]byte(s), &v) != nil {
			t.Errorf("not JSON: %s", s)
		}
	}
}

func shapeLines(t *testing.T, text string) []Line {
	t.Helper()
	var b strings.Builder
	for _, row := range strings.Fields(text) {
		clock, size, _ := strings.Cut(row, "=")
		n, err := strconv.Atoi(size)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString("[" + clock + "] " + strings.Repeat("ж", n) + "\n")
	}
	return ReadLines(b.String(), -1)
}

func TestTheCutsAreTheMeasuredOnes(t *testing.T) {
	e := expected(t)
	for _, c := range e.Cuts {
		sh := e.Shapes[c.Text]
		lines := shapeLines(t, sh.Lines)
		rate := Rate{Num: sh.Rate[0], Den: sh.Rate[1]}
		count := func(text string) (int, error) { return rate.Tokens(len([]rune(text))), nil }
		parts := Cut(lines, c.Pieces)
		if c.Pieces == 0 {
			var err error
			if parts, err = Choose(lines, count, 1); err != nil {
				t.Fatal(err)
			}
		}
		var got []cutPart
		at := 0
		for _, p := range parts {
			n, _ := count(Body(p))
			got = append(got, cutPart{Line: at, First: p[0].Clock, Last: p[len(p)-1].Clock, Lines: len(p), Chars: len([]rune(Body(p))), Tokens: n})
			at += len(p)
		}
		if !reflect.DeepEqual(got, c.Parts) {
			t.Errorf("%s into %d\n got %+v\nwant %+v", c.Text, c.Pieces, got, c.Parts)
		}
		if n := len([]rune(Body(lines))); n != c.Chars || rate.Tokens(n) != c.Tokens {
			t.Errorf("%s: %d characters, %d tokens", c.Text, n, rate.Tokens(n))
		}
	}
}

func TestRateByTheLettersOfTheText(t *testing.T) {
	for _, c := range []struct {
		text string
		want Rate
	}{
		{"abc 12", Rate{117, 3}},
		{"ab жж", Rate{162, 4}},
		{"会议", Rate{200, 2}},
		{"12 ...", Rate{39, 1}},
	} {
		if got := RateOf(c.text); got != c.want {
			t.Errorf("%q: %+v", c.text, got)
		}
	}
	if n := (Rate{39, 1}).Tokens(100); n != 39 {
		t.Errorf("%d", n)
	}
	if n := (Rate{39, 1}).Tokens(101); n != 40 {
		t.Errorf("%d", n)
	}
}

func TestLinesOfAFile(t *testing.T) {
	text := "\ufeffHoldToType subtitles · 2026-12-17 23:59 · language: en · model: m\r\n\r\n" +
		"[23:59:50] one\r\n[broken] no\r\n[23:59:61] no\r\n[23:59:55]   \r\n" +
		"HoldToType subtitles · 2026-12-18 00:00 · translation: en → ru · by: x\n\n" +
		"[00:00:05] two  three\n[00:00:03] four\n[12:00:00] five"
	got := ReadLines(text, 23*3600+59*60+45)
	want := []Line{
		{86390, "23:59:50", "one"},
		{86405, "00:00:05", "two three"},
		{86405, "00:00:03", "four"},
		{86400 + 12*3600, "12:00:00", "five"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	late := ReadLines("[00:00:10] after midnight", 23*3600+59*60)
	if len(late) != 1 || late[0].At != 86410 {
		t.Fatalf("a file that begins after midnight: %+v", late)
	}
	early := ReadLines("[10:00:00] a", 10*3600+2)
	if len(early) != 1 || early[0].At != 36000 {
		t.Fatalf("a line a little before the stamp: %+v", early)
	}
	if Clock(86405) != "00:00:05" {
		t.Fatal(Clock(86405))
	}
}

func TestNamesAndIDs(t *testing.T) {
	const id = "2026-12-17_17-31-05"
	for name, want := range map[string][2]string{
		id + ".txt":                {KindOriginal, ""},
		id + "_original.txt":       {KindOriginal, ""},
		id + "_original_EN.txt":    {KindOriginal, "en"},
		id + "_translation_RU.txt": {KindTranslation, "ru"},
		id + "_summary_PL.txt":     {KindSummary, "pl"},
		id + "_summary.txt":        {KindSummary, ""},
	} {
		f, ok := parseName(name)
		if !ok || f.Kind != want[0] || f.Lang != want[1] || f.ID != id {
			t.Errorf("%s: %+v %v", name, f, ok)
		}
	}
	for _, name := range []string{id + "_EN.txt", id + "_other.txt", id + ".srt", id + "_123.tmp", "notes.txt", "2026-13-17_17-31-05.txt", "x" + id + ".txt"} {
		if f, ok := parseName(name); ok {
			t.Errorf("%s taken as %+v", name, f)
		}
	}
	for _, bad := range []string{"", "..", id + "/..", "..\\" + id, id + "\n", "2026-12-17", "2026-12-17_25-00-00"} {
		if ValidID(bad) {
			t.Errorf("%q passes as an id", bad)
		}
	}
	if !ValidID(id) {
		t.Error("a good id does not pass")
	}
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ids(list []Info) []string {
	out := []string{}
	for _, x := range list {
		out = append(out, x.ID)
	}
	return out
}

func TestTheListOfMeetings(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Dir: dir}
	const a, b, c, d = "2026-12-17_17-31-00", "2026-12-18_23-59-00", "2026-12-19_10-00-00", "2026-12-19_11-00-00"
	put(t, dir, a+"_original_EN.txt", "HoldToType subtitles · 2026-12-17 17:31 · original · language: en · model: m\r\n\r\n[17:31:10] Hello there.\r\n[17:41:10] The budget is agreed.\r\n")
	put(t, dir, a+"_translation_RU.txt", "HoldToType subtitles · 2026-12-17 17:31 · translation: en → ru · by: g\r\n\r\n[17:31:10] Привет.\r\n[17:41:10] Бюджет согласован.\r\n")
	put(t, dir, a+"_summary_RU.txt", Format(Summary{Title: "Запуск", Brief: "Говорили о сроках.", Lang: "ru", By: "g", Decided: []Item{{"Да, запускаем.", 63100}}, Todo: []Task{{Text: "Подготовить список", Who: "Jessica", At: -1}}}, time.Now()))
	put(t, dir, b+"_original.txt", "head\n\n[23:59:30] one\n[00:03:00] two\n")
	put(t, dir, b+"_translation_DE.txt", "h · translation: en → de · by: x\n\n[23:59:30] eins\n[00:02:00] drei\n[00:02:30] vier\n")
	put(t, dir, b+"_translation_PL.txt", "h · translation: en → pl · by: x\n\n[00:01:00] dwa\n")
	put(t, dir, c+".txt", "h\n\n[10:00:00] short\n[10:00:59] talk\n")
	put(t, dir, d+"_translation_RU.txt", "h · translation: auto → ru · by: x\n\n[11:00:00] только\n[11:01:00] перевод\n")
	put(t, dir, "notes.txt", "[10:00:00] x\n[12:00:00] y\n")

	list, total, err := s.List("", "")
	if err != nil || total != 3 || !reflect.DeepEqual(ids(list), []string{d, b, a}) {
		t.Fatalf("%v %d %v", ids(list), total, err)
	}
	one := list[2]
	if one.Seconds != 600 || one.First != "Привет. Бюджет согласован." || !one.Sum || one.Title != "Запуск" || one.Decided != 1 || one.Todo != 1 || one.Open != 0 {
		t.Fatalf("%+v", one)
	}
	if list[1].Seconds != 210 || list[1].First != "eins drei vier" || list[1].Sum {
		t.Fatalf("over midnight: %+v", list[1])
	}
	if list[0].Seconds != 60 {
		t.Fatalf("translation only: %+v", list[0])
	}
	for query, want := range map[string][]string{
		"БЮДЖЕТ согласован": {a}, "the budget": {a}, "jessica": {a}, "срокАх": {a}, "dwa": {b}, "перевод": {d}, "budget the": {}, "subtitles": {}, "  ": {d, b, a},
	} {
		got, n, err := s.List(query, "")
		if err != nil || n != 3 || !reflect.DeepEqual(ids(got), want) {
			t.Errorf("%q: %v %d %v", query, ids(got), n, err)
		}
	}
	if got, n, _ := s.List("", a); n != 2 || len(got) != 2 {
		t.Errorf("the meeting that is on now is in the list: %v", ids(got))
	}

	m, err := s.Load(a)
	if err != nil || m.Summary == nil || m.Summary.Title != "Запуск" || len(m.Versions) != 2 {
		t.Fatalf("%+v %v", m, err)
	}
	if m.Versions[0].Kind != KindTranslation || m.Versions[0].Lang != "ru" || m.Versions[1].Lang != "en" || m.Source()[0].Text != "Hello there." {
		t.Fatalf("%+v", m.Versions)
	}
	m, err = s.Load(b)
	if err != nil || len(m.Versions) != 2 || m.Versions[0].Lang != "de" {
		t.Fatalf("%+v %v", m, err)
	}
	var said []string
	for _, l := range m.Versions[0].Lines {
		said = append(said, l.Text)
	}
	if strings.Join(said, " ") != "eins dwa drei vier" {
		t.Fatalf("two translations: %v", said)
	}
	if m, err = s.Load(d); err != nil || m.Source()[0].Text != "только" {
		t.Fatalf("the translation is the source when the original is gone: %+v %v", m, err)
	}
	for _, id := range []string{c, "2020-01-01_00-00-00", "../x"} {
		if _, err := s.Load(id); err != ErrNoMeeting {
			t.Errorf("%s: %v", id, err)
		}
	}
	if list, total, err := (&Store{Dir: filepath.Join(dir, "none")}).List("", ""); err != nil || total != 0 || list == nil {
		t.Errorf("no folder: %v %d %v", list, total, err)
	}
}

func TestTheFactsAreReadAgainOnlyWhenTheFileChanged(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Dir: dir}
	const name = "2026-12-17_17-31-00.txt"
	put(t, dir, name, "h\n\n[17:31:00] aaa\n[17:35:00] bbb\n")
	when := time.Now().Add(-time.Hour)
	path := filepath.Join(dir, name)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
	first := func() string {
		list, _, err := s.List("", "")
		if err != nil || len(list) != 1 {
			t.Fatalf("%v %v", list, err)
		}
		return list[0].First
	}
	if first() != "aaa bbb" {
		t.Fatal(first())
	}
	put(t, dir, name, "h\n\n[17:31:00] ccc\n[17:35:00] ddd\n")
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
	if first() != "aaa bbb" {
		t.Fatal("the file was read again although nothing about it changed")
	}
	if err := os.Chtimes(path, when.Add(time.Minute), when.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if first() != "ccc ddd" {
		t.Fatal("a changed file was not read again")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if list, _, _ := s.List("", ""); len(list) != 0 || len(s.known) != 0 {
		t.Fatalf("%v %v", list, s.known)
	}
}

func TestMinutesAndFirstWords(t *testing.T) {
	for sec, want := range map[int]int{0: 1, 60: 1, 89: 1, 90: 2, 3600: 60} {
		if got := Minutes(sec); got != want {
			t.Errorf("%d: %d", sec, got)
		}
	}
	if got := firstWords([]Line{{Text: strings.Repeat("ж", 239)}, {Text: "abc"}}); len([]rune(got)) > firstLength {
		t.Errorf("%d characters", len([]rune(got)))
	}
}

var wholeSummary = Summary{
	Title: "Подготовка — к запуску", Brief: "Две фразы. И ещё одна.", By: "Gemma 4 E4B",
	Topics:  []Topic{{"Бюджет", "Одна фраза.", 62100}, {"Сроки", "Ещё — одна.", 62200}, {"Без места", "Текст.", -1}, {"", "Без имени.", 62300}},
	Decided: []Item{{"Запуск во вторник.", 62101}, {"Без времени.", -1}},
	Todo:    []Task{{Text: "Список рисков — короткий", Who: "Jessica", When: "до пятницы", At: 62102}, {Text: "Только срок", When: "завтра", At: -1}, {Text: "Без всего", At: 62103}},
	Open:    []Item{{"Кто отвечает?", 62104}},
}

func joinedOwners(s Summary) Summary {
	todo := make([]Task, len(s.Todo))
	for i, x := range s.Todo {
		todo[i] = Task{Text: x.Text, Who: x.By(), At: x.At}
	}
	s.Todo = todo
	return s
}

func TestTheFileComesBackTheSameInEveryLanguage(t *testing.T) {
	start := time.Date(2026, 12, 17, 17, 0, 0, 0, time.Local)
	for lang := range fileHeadings {
		s := wholeSummary
		s.Lang = lang
		text := Format(s, start)
		if strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") || strings.HasPrefix(text, "\ufeff") {
			t.Errorf("%s: line ends or a BOM", lang)
		}
		for what, variant := range map[string]string{
			"as written": text,
			"BOM, LF":    "\ufeff" + strings.ReplaceAll(text, "\r\n", "\n"),
			"more empty": strings.ReplaceAll(text, "\r\n\r\n", "\r\n\r\n  \r\n\r\n"),
		} {
			if got := Parse(variant, 61200); !reflect.DeepEqual(got, joinedOwners(s)) {
				t.Errorf("%s, %s\n got %+v\nwant %+v\n%s", lang, what, got, joinedOwners(s), variant)
			}
		}
	}
}

func TestAFileWithMissingPartsAndCorrections(t *testing.T) {
	start := time.Date(2026, 12, 17, 23, 50, 0, 0, time.Local)
	s := Summary{Lang: "en", By: "x", Open: []Item{{"Who?", 86400 + 60}}}
	text := Format(s, start)
	if want := "HoldToType summary · 2026-12-17 23:50 · language: en · by: x\r\n\r\nOpen questions\r\n[00:01:00] Who?\r\n"; text != want {
		t.Fatalf("%q", text)
	}
	if got := Parse(text, 23*3600+50*60); !reflect.DeepEqual(got, s) {
		t.Fatalf("after midnight: %+v", got)
	}
	got := Parse("My own title\n\nDECIDED:\n[10:00:00] a\nwithout a time\n\nСделать\n[10:00:01] b\u00a0— Ann\n\nFrom nowhere\n", 36000)
	want := Summary{Title: "My own title", Decided: []Item{{"a", 36000}, {"without a time", -1}}, Todo: []Task{{Text: "b", Who: "Ann", At: 36001}, {Text: "From nowhere", At: -1}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	trap := Summary{Title: "Decided", Brief: "To do", Lang: "en", By: "x", Topics: []Topic{{"Open questions", "[10:00:00] Decided", -1}}}
	back := Parse(Format(trap, start), 0)
	if back.Title != "Decided." || back.Brief != "To do." || len(back.Topics) != 1 || back.Topics[0].Name != "Open questions." || back.Topics[0].Text != "Decided." {
		t.Fatalf("a text that looks like a heading: %+v", back)
	}
	if !Parse("", 0).Empty() {
		t.Fatal("an empty file is not empty")
	}
}

func filesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestWritingTheFile(t *testing.T) {
	const id, other = "2026-12-17_17-00-00", "2026-12-17_17-00-01_summary_RU.txt"
	s := wholeSummary
	s.Lang = "ru"
	mine := id + "_summary_RU.txt"
	blocked := errors.New("in use")
	for what, c := range map[string]struct {
		bin    bool
		refuse bool
		fails  int
		moves  int
		ok     bool
		left   []string
	}{
		"bin":                      {bin: true, moves: 1, ok: true, left: []string{mine, other}},
		"bin, two failures":        {bin: true, fails: 2, moves: 3, ok: true, left: []string{mine, other}},
		"bin, the rename is dead":  {bin: true, fails: 99, moves: 10, ok: true, left: []string{mine, other}},
		"bin refuses":              {bin: true, refuse: true, left: []string{id + "_summary_EN.txt", mine, other}},
		"none":                     {moves: 1, ok: true, left: []string{mine, other}},
		"none, two failures":       {fails: 2, moves: 3, ok: true, left: []string{mine, other}},
		"none, the rename is dead": {fails: 99, moves: 10, left: []string{id + "_summary_EN.txt", mine, other}},
	} {
		dir := t.TempDir()
		put(t, dir, id+"_summary_EN.txt", "old")
		put(t, dir, mine, "old")
		put(t, dir, other, "other")
		var order, gone []string
		moves := 0
		disk := Disk{Pause: time.Millisecond, Rename: func(from, to string) error {
			moves++
			order = append(order, "move")
			if moves <= c.fails {
				return blocked
			}
			return os.Rename(from, to)
		}}
		if c.bin {
			disk.Recycle = func(paths []string) error {
				order = append(order, "bin")
				if c.refuse {
					return blocked
				}
				for _, p := range paths {
					gone = append(gone, filepath.Base(p))
					if err := os.Remove(p); err != nil {
						return err
					}
				}
				return nil
			}
		}
		path, err := disk.WriteSummary(dir, id, s)
		if (err == nil) != c.ok || moves != c.moves {
			t.Errorf("%s: %v after %d moves", what, err, moves)
		}
		if got := filesIn(t, dir); !reflect.DeepEqual(got, c.left) {
			t.Errorf("%s: files %v", what, got)
		}
		if c.bin && (order[0] != "bin" || (!c.refuse && !reflect.DeepEqual(gone, []string{id + "_summary_EN.txt", mine}))) {
			t.Errorf("%s: order %v, in the bin %v", what, order, gone)
		}
		raw, rerr := os.ReadFile(filepath.Join(dir, mine))
		if rerr != nil {
			t.Fatal(rerr)
		}
		if !c.ok {
			if string(raw) != "old" {
				t.Errorf("%s: the old summary is lost", what)
			}
			continue
		}
		if filepath.Base(path) != mine || !reflect.DeepEqual(Parse(string(raw), 61200), joinedOwners(s)) {
			t.Errorf("%s: %s %s", what, path, raw)
		}
	}
	if _, err := (Disk{}).WriteSummary(t.TempDir(), "../x", s); err == nil {
		t.Fatal("a bad id was written")
	}
}

func TestEverythingOfOneMeeting(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Dir: dir}
	const id = "2026-12-17_17-00-00"
	for _, name := range []string{id + ".txt", id + "_summary_RU.txt", id + "_123.tmp", "2026-12-17_17-00-01_5.tmp", "2026-12-17_17-00-01.txt"} {
		put(t, dir, name, "x")
	}
	got, err := s.PathsOf(id)
	var names []string
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	if err != nil || !reflect.DeepEqual(names, []string{id + ".txt", id + "_summary_RU.txt", id + "_123.tmp"}) {
		t.Fatalf("%v %v", names, err)
	}
	if got, err := s.PathsOf("2020-01-01_00-00-00"); err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := s.PathsOf("*"); err == nil {
		t.Fatal("a pattern passes as an id")
	}
}
