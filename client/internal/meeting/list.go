package meeting

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	KindOriginal    = "orig"
	KindTranslation = "tr"
	KindSummary     = "sum"

	MinSeconds  = 60
	AutoSeconds = 5 * 60
	firstLength = 240
	stampLayout = "2006-01-02_15-04-05"
)

var (
	idRe   = regexp.MustCompile(`^\d{4}-\d\d-\d\d_\d\d-\d\d-\d\d$`)
	nameRe = regexp.MustCompile(`^(\d{4}-\d\d-\d\d_\d\d-\d\d-\d\d)(?:_(original|translation|summary))?(?:_([A-Z]+))?\.txt$`)
	toRe   = regexp.MustCompile(`· translation: \S+ → (\S+)`)

	ErrNoMeeting = errors.New("there is no such meeting")
)

func ValidID(id string) bool {
	_, ok := StartOf(id)
	return ok
}

func StartOf(id string) (time.Time, bool) {
	if !idRe.MatchString(id) {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation(stampLayout, id, time.Local)
	return t, err == nil
}

func StampOf(t time.Time) string { return t.Format(stampLayout) }

func startSeconds(id string) int {
	t, _ := StartOf(id)
	return t.Hour()*3600 + t.Minute()*60 + t.Second()
}

type File struct {
	ID   string
	Kind string
	Lang string
	Name string
	Size int64
	Time time.Time
}

func parseName(name string) (File, bool) {
	m := nameRe.FindStringSubmatch(name)
	if m == nil || !ValidID(m[1]) {
		return File{}, false
	}
	f := File{ID: m[1], Name: name, Lang: strings.ToLower(m[3])}
	switch m[2] {
	case "":
		if m[3] != "" {
			return File{}, false
		}
		f.Kind = KindOriginal
	case "original":
		f.Kind = KindOriginal
	case "translation":
		f.Kind = KindTranslation
	case "summary":
		f.Kind = KindSummary
	}
	return f, true
}

func headerLang(text, kind string) string {
	head, _, _ := strings.Cut(strings.TrimPrefix(text, "\ufeff"), "\n")
	re := headLang
	if kind == KindTranslation {
		re = toRe
	}
	m := re.FindStringSubmatch(strings.TrimSpace(head))
	if m == nil || m[1] == "auto" {
		return ""
	}
	return strings.ToLower(m[1])
}

type facts struct {
	size  int64
	time  time.Time
	lang  string
	count int
	from  int
	to    int
	first string

	title   string
	brief   string
	decided int
	todo    int
	open    int
}

type Store struct {
	Dir string

	mu    sync.Mutex
	known map[string]facts
}

func (s *Store) read(f File) (string, error) {
	raw, err := os.ReadFile(filepath.Join(s.Dir, f.Name))
	return strings.ToValidUTF8(string(raw), ""), err
}

func firstWords(lines []Line) string {
	var b strings.Builder
	n := 0
	for _, l := range lines {
		if n > 0 {
			b.WriteByte(' ')
			n++
		}
		for _, r := range l.Text {
			if n >= firstLength {
				return strings.TrimSpace(b.String())
			}
			b.WriteRune(r)
			n++
		}
		if n >= firstLength {
			break
		}
	}
	return strings.TrimSpace(b.String())
}

func factsOf(f File, text string) facts {
	out := facts{size: f.Size, time: f.Time, lang: f.Lang}
	if f.Kind == KindSummary {
		sum := Parse(text, startSeconds(f.ID))
		if sum.Lang != "" {
			out.lang = sum.Lang
		}
		out.title, out.brief = sum.Title, sum.Brief
		out.decided, out.todo, out.open = len(sum.Decided), len(sum.Todo), len(sum.Open)
		if !sum.Empty() {
			out.count = 1
		}
		return out
	}
	if l := headerLang(text, f.Kind); l != "" {
		out.lang = l
	}
	lines := ReadLines(text, startSeconds(f.ID))
	out.count = len(lines)
	if len(lines) > 0 {
		out.from, out.to = lines[0].At, lines[len(lines)-1].At
		out.first = firstWords(lines)
	}
	return out
}

func (s *Store) facts(f File) (facts, error) {
	s.mu.Lock()
	k, ok := s.known[f.Name]
	s.mu.Unlock()
	if ok && k.size == f.Size && k.time.Equal(f.Time) {
		return k, nil
	}
	text, err := s.read(f)
	if err != nil {
		return facts{}, err
	}
	k = factsOf(f, text)
	s.mu.Lock()
	if s.known == nil {
		s.known = map[string]facts{}
	}
	s.known[f.Name] = k
	s.mu.Unlock()
	return k, nil
}

func (s *Store) scan() (map[string][]File, error) {
	entries, err := os.ReadDir(s.Dir)
	if os.IsNotExist(err) {
		return map[string][]File{}, nil
	}
	if err != nil {
		return nil, err
	}
	out, names := map[string][]File{}, map[string]bool{}
	for _, e := range entries {
		f, ok := parseName(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		f.Size, f.Time = info.Size(), info.ModTime()
		out[f.ID] = append(out[f.ID], f)
		names[f.Name] = true
	}
	s.mu.Lock()
	for name := range s.known {
		if !names[name] {
			delete(s.known, name)
		}
	}
	s.mu.Unlock()
	return out, nil
}

func kindOf(files []File, kind string) []File {
	var out []File
	for _, f := range files {
		if f.Kind == kind {
			out = append(out, f)
		}
	}
	return out
}

func newest(files []File) (File, bool) {
	var best File
	for i, f := range files {
		if i == 0 || f.Time.After(best.Time) || (f.Time.Equal(best.Time) && f.Name < best.Name) {
			best = f
		}
	}
	return best, len(files) > 0
}

type span struct {
	count int
	from  int
	to    int
	first string
}

func (s *Store) span(files []File) (span, error) {
	var out span
	for _, f := range files {
		k, err := s.facts(f)
		if err != nil {
			return span{}, err
		}
		if k.count == 0 {
			continue
		}
		if out.count == 0 || k.from < out.from {
			out.from, out.first = k.from, k.first
		}
		if out.count == 0 || k.to > out.to {
			out.to = k.to
		}
		out.count += k.count
	}
	return out, nil
}

type Info struct {
	ID      string
	At      time.Time
	Seconds int
	First   string
	Sum     bool
	Title   string
	Brief   string
	Decided int
	Todo    int
	Open    int
}

func Minutes(seconds int) int {
	if n := (seconds + 30) / 60; n > 1 {
		return n
	}
	return 1
}

func (s *Store) info(id string, files []File) (Info, bool, error) {
	orig, err := s.span(kindOf(files, KindOriginal))
	if err != nil {
		return Info{}, false, err
	}
	tr, err := s.span(kindOf(files, KindTranslation))
	if err != nil {
		return Info{}, false, err
	}
	base := orig
	if base.count == 0 {
		base = tr
	}
	start, _ := StartOf(id)
	out := Info{ID: id, At: start, Seconds: base.to - base.from, First: tr.first}
	if base.count == 0 || out.Seconds < MinSeconds {
		return Info{}, false, nil
	}
	if out.First == "" {
		out.First = orig.first
	}
	if f, ok := newest(kindOf(files, KindSummary)); ok {
		k, err := s.facts(f)
		if err != nil {
			return Info{}, false, err
		}
		if k.count > 0 {
			out.Sum, out.Title, out.Brief = true, k.title, k.brief
			out.Decided, out.Todo, out.Open = k.decided, k.todo, k.open
		}
	}
	return out, true, nil
}

func (s *Store) holds(files []File, query string) bool {
	for _, f := range files {
		text, err := s.read(f)
		if err != nil {
			continue
		}
		var b strings.Builder
		if f.Kind == KindSummary {
			sum := Parse(text, startSeconds(f.ID))
			rows := []string{sum.Title, sum.Brief}
			for _, x := range sum.Topics {
				rows = append(rows, x.Name, x.Text)
			}
			for _, x := range sum.Decided {
				rows = append(rows, x.Text)
			}
			for _, x := range sum.Todo {
				rows = append(rows, x.Text, x.By())
			}
			for _, x := range sum.Open {
				rows = append(rows, x.Text)
			}
			b.WriteString(strings.Join(rows, "\n"))
		} else {
			for _, l := range ReadLines(text, startSeconds(f.ID)) {
				b.WriteString(l.Text)
				b.WriteByte(' ')
			}
		}
		if strings.Contains(strings.ToLower(b.String()), query) {
			return true
		}
	}
	return false
}

func shownFiles(files []File) []File {
	out := append(kindOf(files, KindOriginal), kindOf(files, KindTranslation)...)
	if f, ok := newest(kindOf(files, KindSummary)); ok {
		out = append(out, f)
	}
	return out
}

func (s *Store) List(query string, skip ...string) ([]Info, int, error) {
	all, err := s.scan()
	if err != nil {
		return nil, 0, err
	}
	query = strings.ToLower(oneLine(query))
	total := 0
	out := []Info{}
	for id, files := range all {
		if slices.Contains(skip, id) {
			continue
		}
		one, ok, err := s.info(id, files)
		if err != nil || !ok {
			continue
		}
		total++
		if query == "" || s.holds(shownFiles(files), query) {
			out = append(out, one)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, total, nil
}

type Version struct {
	Kind  string
	Lang  string
	Lines []Line
}

type Meeting struct {
	Info
	Summary  *Summary
	Versions []Version
	Files    []File
}

func (s *Store) version(files []File, kind string) (Version, error) {
	out := Version{Kind: kind}
	most := 0
	for _, f := range kindOf(files, kind) {
		text, err := s.read(f)
		if err != nil {
			return out, err
		}
		lines := ReadLines(text, startSeconds(f.ID))
		lang := headerLang(text, kind)
		if lang == "" {
			lang = f.Lang
		}
		if len(lines) > most {
			most, out.Lang = len(lines), lang
		}
		out.Lines = append(out.Lines, lines...)
	}
	sort.SliceStable(out.Lines, func(i, j int) bool { return out.Lines[i].At < out.Lines[j].At })
	return out, nil
}

func (s *Store) Load(id string) (*Meeting, error) {
	if !ValidID(id) {
		return nil, ErrNoMeeting
	}
	all, err := s.scan()
	if err != nil {
		return nil, err
	}
	files := all[id]
	info, ok, err := s.info(id, files)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNoMeeting
	}
	m := &Meeting{Info: info, Files: files}
	for _, kind := range []string{KindTranslation, KindOriginal} {
		v, err := s.version(files, kind)
		if err != nil {
			return nil, err
		}
		if len(v.Lines) > 0 {
			m.Versions = append(m.Versions, v)
		}
	}
	if f, ok := newest(kindOf(files, KindSummary)); ok && info.Sum {
		text, err := s.read(f)
		if err != nil {
			return nil, err
		}
		sum := Parse(text, startSeconds(id))
		if sum.Lang == "" {
			sum.Lang = f.Lang
		}
		m.Summary = &sum
	}
	return m, nil
}

func (m *Meeting) Source() []Line {
	for _, kind := range []string{KindOriginal, KindTranslation} {
		for _, v := range m.Versions {
			if v.Kind == kind {
				return v.Lines
			}
		}
	}
	return nil
}

func (s *Store) Files(id string) ([]File, error) {
	if !ValidID(id) {
		return nil, ErrNoMeeting
	}
	all, err := s.scan()
	if err != nil {
		return nil, err
	}
	return all[id], nil
}

func (s *Store) PathsOf(id string) ([]string, error) {
	files, err := s.Files(id)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		out = append(out, filepath.Join(s.Dir, f.Name))
	}
	if len(out) == 0 {
		return nil, nil
	}
	left, err := filepath.Glob(filepath.Join(s.Dir, id+"_*.tmp"))
	if err != nil {
		return nil, err
	}
	return append(out, left...), nil
}

func (s *Store) FileFor(id, kind string) (string, error) {
	files, err := s.Files(id)
	if err != nil {
		return "", err
	}
	f, ok := newest(kindOf(files, kind))
	if !ok {
		return "", ErrNoMeeting
	}
	return filepath.Join(s.Dir, f.Name), nil
}
