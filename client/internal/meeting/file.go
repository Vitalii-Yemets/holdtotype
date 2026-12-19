package meeting

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"holdtotype/internal/appid"
)

const ownerMark = "\u00a0— "

type headings struct {
	brief   string
	decided string
	todo    string
	open    string
	topics  string
}

var fileHeadings = map[string]headings{
	"de": {"Kurz gesagt", "Beschlossen", "Zu erledigen", "Offene Fragen", "Worüber gesprochen wurde"},
	"en": {"In short", "Decided", "To do", "Open questions", "What was talked about"},
	"es": {"En breve", "Decidido", "Por hacer", "Preguntas abiertas", "De qué se habló"},
	"fr": {"En bref", "Décidé", "À faire", "Questions ouvertes", "Ce dont on a parlé"},
	"it": {"In breve", "Deciso", "Da fare", "Domande aperte", "Di cosa si è parlato"},
	"pl": {"W skrócie", "Ustalono", "Do zrobienia", "Otwarte pytania", "O czym rozmawiano"},
	"ru": {"Коротко", "Решили", "Сделать", "Вопросы без ответа", "О чём говорили"},
	"uk": {"Коротко", "Вирішили", "Зробити", "Питання без відповіді", "Про що говорили"},
}

type section int

const (
	secTitle section = iota
	secBrief
	secDecided
	secTodo
	secOpen
	secTopics
)

var sectionOf = func() map[string]section {
	out := map[string]section{}
	for _, h := range fileHeadings {
		for s, text := range map[section]string{secBrief: h.brief, secDecided: h.decided, secTodo: h.todo, secOpen: h.open, secTopics: h.topics} {
			out[strings.ToLower(text)] = s
		}
	}
	return out
}()

func headingAt(row string) (section, bool) {
	s, ok := sectionOf[strings.ToLower(strings.TrimRight(oneLine(row), ": "))]
	return s, ok
}

var bracketRe = regexp.MustCompile(`^\[(\d\d:\d\d:\d\d)\]\s*`)

func SummaryFileName(id, lang string) string {
	return id + "_summary_" + strings.ToUpper(lang) + ".txt"
}

func loose(text string) string {
	text = oneLine(text)
	for {
		m := bracketRe.FindString(text)
		if m == "" {
			break
		}
		text = text[len(m):]
	}
	if _, ok := headingAt(text); ok {
		text += "."
	}
	return text
}

func stamped(at int, text string) string {
	if at < 0 {
		return loose(text)
	}
	return strings.TrimRight("["+Clock(at)+"] "+oneLine(text), " ")
}

func Format(s Summary, start time.Time) string {
	h, ok := fileHeadings[s.Lang]
	if !ok {
		h = fileHeadings["en"]
	}
	blocks := []string{fmt.Sprintf("%s summary · %s · language: %s · by: %s", appid.Name, start.Format("2006-01-02 15:04"), s.Lang, oneLine(s.By))}
	if title := loose(s.Title); title != "" {
		blocks = append(blocks, title)
	}
	if brief := loose(s.Brief); brief != "" {
		blocks = append(blocks, h.brief+"\n"+brief)
	}
	list := func(name string, rows []string) {
		if len(rows) > 0 {
			blocks = append(blocks, name+"\n"+strings.Join(rows, "\n"))
		}
	}
	items := func(in []Item) []string {
		rows := make([]string, len(in))
		for i, x := range in {
			rows[i] = stamped(x.At, x.Text)
		}
		return rows
	}
	list(h.decided, items(s.Decided))
	todo := make([]string, len(s.Todo))
	for i, x := range s.Todo {
		todo[i] = stamped(x.At, x.Text)
		if by := oneLine(x.By()); by != "" {
			todo[i] += ownerMark + by
		}
	}
	list(h.todo, todo)
	list(h.open, items(s.Open))
	for i, x := range s.Topics {
		name := x.Name
		if oneLine(name) == "" && x.At < 0 {
			name = "…"
		}
		block := stamped(x.At, name) + "\n" + loose(x.Text)
		if i == 0 {
			block = h.topics + "\n" + block
		}
		blocks = append(blocks, block)
	}
	return strings.ReplaceAll(strings.Join(blocks, "\n\n")+"\n", "\n", "\r\n")
}

var (
	summaryHead = regexp.MustCompile(`^\S+ summary · \d{4}-\d\d-\d\d \d\d:\d\d`)
	headLang    = regexp.MustCompile(`· language: (\S+)`)
	headBy      = regexp.MustCompile(`· by: (.*)$`)
)

func Parse(text string, start int) Summary {
	var s Summary
	var titles, briefs []string
	sec, first, gap := secTitle, true, true
	for _, raw := range textRows(text) {
		row := strings.TrimSpace(raw)
		if row == "" {
			gap = true
			continue
		}
		if first {
			first = false
			if summaryHead.MatchString(row) {
				if m := headLang.FindStringSubmatch(row); m != nil {
					s.Lang = strings.ToLower(m[1])
				}
				if m := headBy.FindStringSubmatch(row); m != nil {
					s.By = strings.TrimSpace(m[1])
				}
				continue
			}
		}
		if h, ok := headingAt(row); ok {
			sec, gap = h, true
			continue
		}
		at := -1
		if sec != secTitle && sec != secBrief {
			if m := bracketRe.FindStringSubmatch(row); m != nil {
				if clock, ok := clockSeconds(m[1]); ok {
					at = after(clock, start)
				}
				row = row[len(m[0]):]
			}
		}
		switch sec {
		case secTitle:
			titles = append(titles, oneLine(row))
		case secBrief:
			briefs = append(briefs, oneLine(row))
		case secDecided:
			if t := oneLine(row); t != "" {
				s.Decided = append(s.Decided, Item{Text: t, At: at})
			}
		case secOpen:
			if t := oneLine(row); t != "" {
				s.Open = append(s.Open, Item{Text: t, At: at})
			}
		case secTodo:
			by := ""
			if i := strings.LastIndex(row, ownerMark); i >= 0 {
				row, by = row[:i], row[i+len(ownerMark):]
			}
			if t := oneLine(row); t != "" {
				s.Todo = append(s.Todo, Task{Text: t, Who: oneLine(by), At: at})
			}
		case secTopics:
			row = oneLine(row)
			n := len(s.Topics)
			switch {
			case at >= 0 || n == 0 || (gap && s.Topics[n-1].Text != ""):
				s.Topics = append(s.Topics, Topic{Name: row, At: at})
			case s.Topics[n-1].Text == "":
				s.Topics[n-1].Text = row
			default:
				s.Topics[n-1].Text += " " + row
			}
		}
		gap = false
	}
	s.Title = strings.Join(titles, " ")
	s.Brief = strings.Join(briefs, " ")
	return s
}

const (
	renamePause = 100 * time.Millisecond
	renameWait  = time.Second
)

type Disk struct {
	Recycle func(paths []string) error
	Rename  func(from, to string) error
	Pause   time.Duration
}

func (d Disk) rename(from, to string) error {
	move, pause := d.Rename, d.Pause
	if move == nil {
		move = os.Rename
	}
	if pause <= 0 {
		pause = renamePause
	}
	tries := int(renameWait / renamePause)
	for i := 1; ; i++ {
		err := move(from, to)
		if err == nil || i >= tries {
			return err
		}
		time.Sleep(pause)
	}
}

func writeTemp(dir, id, text string) (string, error) {
	tmp, err := os.CreateTemp(dir, id+"_*.tmp")
	if err != nil {
		return "", err
	}
	_, err = tmp.WriteString(text)
	if serr := tmp.Sync(); err == nil {
		err = serr
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

func (d Disk) WriteSummary(dir, id string, s Summary) (string, error) {
	start, ok := StartOf(id)
	if !ok {
		return "", fmt.Errorf("not a meeting: %q", id)
	}
	path := filepath.Join(dir, SummaryFileName(id, s.Lang))
	text := Format(s, start)
	tmp, err := writeTemp(dir, id, text)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	old := summaryPaths(dir, id)
	if d.Recycle == nil {
		if err := d.rename(tmp, path); err != nil {
			return "", err
		}
		for _, p := range old {
			if filepath.Base(p) != filepath.Base(path) {
				_ = os.Remove(p)
			}
		}
		return path, nil
	}
	if len(old) > 0 {
		if err := d.Recycle(old); err != nil {
			return "", err
		}
	}
	if d.rename(tmp, path) == nil {
		return path, nil
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func summaryPaths(dir, id string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if f, ok := parseName(e.Name()); ok && !e.IsDir() && f.ID == id && f.Kind == KindSummary {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}
