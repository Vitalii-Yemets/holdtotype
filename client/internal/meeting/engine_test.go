package meeting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type asked struct {
	Model       string  `json:"model"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	Messages    []struct {
		Content string `json:"content"`
	} `json:"messages"`
	Format json.RawMessage `json:"response_format"`
}

func (a asked) system() string { return a.Messages[0].Content }
func (a asked) user() string   { return a.Messages[1].Content }
func (a asked) joining() bool  { return strings.HasPrefix(a.system(), "You get the minutes") }

type answerFunc func(n int, a asked, w *stream)

type stream struct {
	w    http.ResponseWriter
	gone <-chan struct{}
	read int
}

func (s *stream) event(v any) {
	raw, _ := json.Marshal(v)
	fmt.Fprintf(s.w, "data: %s\n\n", raw)
	s.w.(http.Flusher).Flush()
}

func (s *stream) progress(total int) {
	s.read = total
	s.event(map[string]any{"choices": []any{}, "prompt_progress": map[string]int{"total": total, "processed": total / 2}})
}

func (s *stream) text(t string) {
	s.event(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": t}}}})
}

func (s *stream) end(reason string) {
	s.event(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{}, "finish_reason": reason}}})
	s.event(map[string]any{"choices": []any{}, "usage": map[string]int{"prompt_tokens": s.read, "completion_tokens": 10}})
	fmt.Fprint(s.w, "data: [DONE]\n\n")
}

func (s *stream) whole(t string) {
	s.progress(500)
	for len(t) > 0 {
		n := min(40, len(t))
		for n < len(t) && t[n]&0xC0 == 0x80 {
			n++
		}
		s.text(t[:n])
		t = t[n:]
	}
	s.end("stop")
}

type fake struct {
	*httptest.Server
	mu     sync.Mutex
	asked  []asked
	stages []string
	logs   []string
	tokens func(text string) int
}

func (f *fake) requests() []asked {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]asked(nil), f.asked...)
}

func newFake(t *testing.T, answer answerFunc) *fake {
	t.Helper()
	f := &fake{tokens: func(text string) int { return len(text) / 4 }}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/tokenize" {
			var in struct {
				Content string `json:"content"`
			}
			_ = json.Unmarshal(raw, &in)
			_ = json.NewEncoder(w).Encode(map[string]any{"tokens": make([]int, f.tokens(in.Content))})
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var a asked
		_ = json.Unmarshal(raw, &a)
		f.mu.Lock()
		f.asked = append(f.asked, a)
		n := len(f.asked)
		f.mu.Unlock()
		answer(n, a, &stream{w: w, gone: r.Context().Done()})
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fake) engine() *Engine { return &Engine{URL: f.URL, Key: "key"} }

func (f *fake) server() *Engine {
	return &Engine{URL: f.URL + "/", Key: "key", Model: "m", Server: true}
}

func (f *fake) work(lines []Line) Work {
	return Work{Lines: lines, Lang: "ru",
		Stage: func(stage string, part, parts int) {
			f.mu.Lock()
			f.stages = append(f.stages, fmt.Sprintf("%s %d/%d", stage, part, parts))
			f.mu.Unlock()
		},
		Logf: func(format string, args ...any) {
			f.mu.Lock()
			f.logs = append(f.logs, fmt.Sprintf(format, args...))
			f.mu.Unlock()
		}}
}

func talk(n, step int) []Line {
	out := make([]Line, n)
	for i := range out {
		at := 36000 + i*step
		out[i] = Line{At: at, Clock: Clock(at), Text: fmt.Sprintf("sentence number %d", i)}
	}
	return out
}

type entry map[string]string

func answerText(title string, topics, decided, todo, open []entry) string {
	raw, _ := plainJSON(object{{"title", title}, {"brief", "A brief of " + title + "."}, {"topics", orEmpty(topics)}, {"decided", orEmpty(decided)}, {"todo", orEmpty(todo)}, {"open", orEmpty(open)}})
	return string(raw)
}

func orEmpty(l []entry) []entry {
	if l == nil {
		return []entry{}
	}
	return l
}

func topic(name, at string) entry {
	return entry{"name": name, "text": "About " + name + ".", "at": at}
}

func lastClock(a asked) string {
	rows := strings.Split(a.user(), "\n")
	return rows[len(rows)-1][1:9]
}

func simple(title string, a asked) string {
	return answerText(title, []entry{topic("Topic "+title, lastClock(a))}, nil, nil, nil)
}

func failCode(err error) string {
	var f *Fail
	if errors.As(err, &f) {
		return f.Code
	}
	return fmt.Sprint(err)
}

func names(s Summary) []string {
	out := []string{}
	for _, t := range s.Topics {
		out = append(out, t.Name)
	}
	return out
}

func temps(list []asked) []float64 {
	var out []float64
	for _, a := range list {
		out = append(out, a.Temperature)
	}
	return out
}

func TestOneRequestGivesACheckedSummary(t *testing.T) {
	lines := talk(100, 10)
	f := newFake(t, func(n int, a asked, w *stream) {
		w.whole("```json\n" + answerText("Plan",
			[]entry{topic("Later", "10:15:00"), {"name": "No time", "text": "Nothing near.", "at": "03:00:00"}, topic("Near", "10:00:14"), {"name": "empty", "text": "  ", "at": "10:00:00"}},
			[]entry{{"text": "We go on.", "at": "10:00:10"}, {"text": "we go on", "at": "10:00:20"}},
			[]entry{{"what": "We go  on.", "who": "", "when": "", "at": "10:00:30"}, {"what": "Write the list", "who": "Ann", "when": "10:00:40", "at": "10:00:40"}},
			[]entry{{"text": "Who pays?", "at": "bad"}}) + "\n```")
	})
	s, st, err := f.engine().Summarize(context.Background(), f.work(lines))
	if err != nil {
		t.Fatal(err)
	}
	want := Summary{Title: "Plan", Brief: "A brief of Plan.", Lang: "ru",
		Topics:  []Topic{{"Near", "About Near.", 36010}, {"Later", "About Later.", 36900}, {"No time", "Nothing near.", -1}},
		Decided: []Item{{"We go on.", 36010}},
		Todo:    []Task{{Text: "Write the list", Who: "Ann", At: 36040}},
		Open:    []Item{{"Who pays?", -1}}}
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("\n got %+v\nwant %+v", s, want)
	}
	if st.Parts != 1 || st.Requests != 1 || st.Attempt != 1 || st.Read != 500 || st.Written != 10 || st.Moved != 1 || st.Lost != 2 {
		t.Fatalf("%+v", st)
	}
	if !reflect.DeepEqual(f.stages, []string{"read 1/1", "write 1/1"}) {
		t.Fatalf("%v", f.stages)
	}
	a := f.requests()[0]
	if a.Temperature != 0 || a.MaxTokens != AnswerTokens || a.system() != Instruction("ru") || a.user() != Body(lines) {
		t.Fatalf("%+v", a)
	}
}

func TestTheSecondAttempt(t *testing.T) {
	lines := talk(20, 10)
	for what, bad := range map[string]func(a asked, w *stream){
		"not JSON":  func(a asked, w *stream) { w.whole("I cannot do that.") },
		"nothing":   func(a asked, w *stream) { w.whole(`{"title": "x", "brief": " ", "topics": []}`) },
		"cut off":   func(a asked, w *stream) { w.progress(500); w.text(simple("x", a)); w.end("length") },
		"repeating": func(a asked, w *stream) { w.progress(500); repeatForever(w) },
	} {
		for _, again := range []bool{false, true} {
			f := newFake(t, func(n int, a asked, w *stream) {
				if n == 1 {
					bad(a, w)
					return
				}
				w.whole(simple("Good", a))
			})
			work := f.work(lines)
			work.Again = again
			s, st, err := f.engine().Summarize(context.Background(), work)
			if err != nil || s.Title != "Good" || st.Attempt != 2 {
				t.Fatalf("%s: %+v %+v %v", what, s, st, err)
			}
			want := []float64{0, 0.3}
			if again {
				want = []float64{0.3, 0.3}
			}
			if got := temps(f.requests()); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: temperatures %v", what, got)
			}
		}
		f := newFake(t, func(n int, a asked, w *stream) {
			if n > 2 || what != "cut off" {
				bad(a, w)
				return
			}
			w.whole("{")
		})
		if _, _, err := f.engine().Summarize(context.Background(), f.work(lines)); failCode(err) != FailEmpty {
			t.Errorf("%s twice: %v", what, err)
		}
		if n := len(f.requests()); n != 2 {
			t.Errorf("%s twice: %d requests", what, n)
		}
	}
}

func repeatForever(w *stream) {
	for i := 0; i < 5000; i++ {
		select {
		case <-w.gone:
			return
		default:
			w.text("again and again ")
		}
	}
	w.end("stop")
}

func TestOnePieceMore(t *testing.T) {
	lines := talk(40, 10)
	for what, bad := range map[string]struct {
		answer func(a asked, w *stream)
		before int
	}{
		"does not fit": {func(a asked, w *stream) { w.progress(ContextTokens - AnswerTokens + 1); <-w.gone }, 1},
		"refused as too long": {func(a asked, w *stream) {
			w.w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w.w, `{"error":{"code":400,"type":"exceed_context_size_error","n_prompt_tokens":30000}}`)
		}, 1},
		"both answers cut off": {func(a asked, w *stream) { w.progress(500); w.text("{"); w.end("length") }, 2},
	} {
		f := newFake(t, func(n int, a asked, w *stream) {
			switch {
			case n <= bad.before:
				bad.answer(a, w)
			case a.joining():
				w.whole(`{"title": "Both", "brief": "Both parts."}`)
			default:
				w.whole(simple(fmt.Sprint("part ", n-bad.before), a))
			}
		})
		s, st, err := f.engine().Summarize(context.Background(), f.work(lines))
		if err != nil || st.Parts != 2 || s.Title != "Both" || s.Brief != "Both parts." || !reflect.DeepEqual(names(s), []string{"Topic part 1", "Topic part 2"}) {
			t.Fatalf("%s: %+v %+v %v", what, s, st, err)
		}
		f = newFake(t, func(n int, a asked, w *stream) { bad.answer(a, w) })
		if _, _, err := f.engine().Summarize(context.Background(), f.work(lines)); failCode(err) != FailEmpty {
			t.Errorf("%s, always: %v", what, err)
		}
		if n := len(f.requests()); n != 2*bad.before {
			t.Errorf("%s, always: %d requests", what, n)
		}
	}
}

func TestPartsAndTheJoiningRequest(t *testing.T) {
	lines := talk(40, 10)
	long := func(text string) int { return len(text) * PieceTokens / 800 }
	for what, c := range map[string]struct {
		join  func(w *stream)
		title string
		brief string
		asks  int
	}{
		"good":           {func(w *stream) { w.whole(`{"title": "Whole", "brief": "All of it."}`) }, "Whole", "All of it.", 1},
		"unusable title": {func(w *stream) { w.whole(`{"title": "Plan plan plan", "brief": "All of it."}`) }, "", "All of it.", 1},
		"not JSON":       {func(w *stream) { w.whole("no") }, "", "A brief of p1. A brief of p2.", 2},
		"an error":       {func(w *stream) { w.w.WriteHeader(http.StatusInternalServerError) }, "", "A brief of p1. A brief of p2.", 1},
	} {
		joins := 0
		f := newFake(t, func(n int, a asked, w *stream) {
			if a.joining() {
				joins++
				c.join(w)
				return
			}
			text := answerText(fmt.Sprint("p", n), []entry{topic(fmt.Sprint("t", n), lastClock(a))}, []entry{{"text": "The same decision", "at": lastClock(a)}}, nil, nil)
			w.whole(text)
		})
		f.tokens = long
		work := f.work(lines)
		s, st, err := f.engine().Summarize(context.Background(), work)
		if err != nil || st.Parts != 2 {
			t.Fatalf("%s: %+v %v", what, st, err)
		}
		if s.Title != c.title || s.Brief != c.brief || joins != c.asks || len(s.Decided) != 1 || len(s.Topics) != 2 {
			t.Errorf("%s: %d joining requests, %+v", what, joins, s)
		}
		if want := []string{"read 1/2", "write 1/2", "read 2/2", "write 2/2"}; !reflect.DeepEqual(f.stages, want) {
			t.Errorf("%s: stages %v", what, f.stages)
		}
	}
}

func TestATitleThatIsARepetitionIsAskedForAgain(t *testing.T) {
	f := newFake(t, func(n int, a asked, w *stream) {
		if a.joining() {
			if strings.Contains(a.user(), "Part 1\nProjekt") {
				t.Error("the bad title was sent again")
			}
			w.whole(`{"title": "Remote", "brief": "Another brief."}`)
			return
		}
		w.whole(simple("Projekt projekt projekt", a))
	})
	s, st, err := f.engine().Summarize(context.Background(), f.work(talk(20, 10)))
	if err != nil || s.Title != "Remote" || s.Brief != "A brief of Projekt projekt projekt." || st.Requests != 2 {
		t.Fatalf("%+v %+v %v", s, st, err)
	}
}

func TestTheRestOfAPiece(t *testing.T) {
	lines := talk(100, 10)
	main := answerText("Plan", []entry{topic("First", "10:01:00"), topic("Second", "10:05:00")}, []entry{{"text": "A decision of the piece", "at": "10:05:00"}}, nil, nil)
	for what, c := range map[string]struct {
		rest func(a asked, w *stream)
		want []string
	}{
		"topics": {func(a asked, w *stream) {
			w.progress(300)
			w.text(`{"title": "x", "brief": "y", "topics": [{"name": "Third", "text": "About it.", "at": "10:09:00"}, {"name": "second", "text": "Once more.", "at": "10:10:00"}], "dec`)
			w.text(`ided": [{"text": "Not wanted`)
			select {
			case <-w.gone:
			case <-time.After(5 * time.Second):
				t.Error("the stream was not stopped at the decisions")
			}
		}, []string{"First", "Second", "Third"}},
		"an error": {func(a asked, w *stream) { w.w.WriteHeader(http.StatusInternalServerError) }, []string{"First", "Second"}},
		"not JSON": {func(a asked, w *stream) { w.whole("no") }, []string{"First", "Second"}},
		"cut off":  {func(a asked, w *stream) { w.progress(300); w.text(`{"title": "x"`); w.end("length") }, []string{"First", "Second"}},
	} {
		f := newFake(t, func(n int, a asked, w *stream) {
			switch n {
			case 1:
				w.whole("no")
			case 2:
				w.whole(main)
			case 3:
				if !strings.HasPrefix(a.user(), "[10:05:10]") || a.Temperature != 0.3 || a.system() != Instruction("ru") {
					t.Errorf("%s: the request for the rest: %v %.40s", what, a.Temperature, a.user())
				}
				c.rest(a, w)
			default:
				t.Errorf("%s: request %d", what, n)
			}
		})
		s, st, err := f.engine().Summarize(context.Background(), f.work(lines))
		if err != nil || !reflect.DeepEqual(names(s), c.want) || len(s.Decided) != 1 || s.Title != "Plan" {
			t.Errorf("%s: %+v %v", what, s, err)
		}
		if st.Rest != len(c.want)-2 {
			t.Errorf("%s: %d new topics", what, st.Rest)
		}
	}
}

func TestWhenTheRestIsNotAskedFor(t *testing.T) {
	lines := talk(100, 10)
	at := func(sec int) Summary { return Summary{Topics: []Topic{{"a", "b", sec}}} }
	if got := restOf(lines, at(36000+740)); len(got) != 25 || got[0].At != 36750 {
		t.Fatalf("%d lines", len(got))
	}
	if restOf(lines, at(36000+750)) != nil {
		t.Error("asked for after 75 %")
	}
	if restOf(talk(19, 10), at(36000)) != nil || restOf(talk(100, 10), Summary{}) != nil {
		t.Error("asked for although the rest is short, or without any topic")
	}
	if got := restOf(talk(21, 10), at(36010)); len(got) != 19 {
		t.Errorf("exactly three minutes: %d lines", len(got))
	}
}

func TestAServerThatRefusesTheSchema(t *testing.T) {
	for _, status := range []int{400, 422, 501} {
		f := newFake(t, func(n int, a asked, w *stream) {
			if len(a.Format) > 0 {
				w.w.WriteHeader(status)
				return
			}
			if !strings.Contains(a.system(), "Answer with one JSON object") || a.Model != "m" {
				t.Errorf("%d: %.80s", status, a.system())
			}
			w.text("<think>a { b }</think>Here it is: " + simple("Good", a))
			w.end("stop")
		})
		s, st, err := f.server().Summarize(context.Background(), f.work(talk(20, 10)))
		if err != nil || s.Title != "Good" || st.Requests != 2 {
			t.Fatalf("%d: %+v %+v %v", status, s, st, err)
		}
	}
	f := newFake(t, func(n int, a asked, w *stream) { w.w.WriteHeader(http.StatusBadRequest) })
	_, _, err := f.server().Summarize(context.Background(), f.work(talk(20, 10)))
	var fail *Fail
	if !errors.As(err, &fail) || fail.Code != FailServer || fail.Status != 400 || len(f.requests()) != 2 {
		t.Fatalf("%v, %d requests", err, len(f.requests()))
	}
	f = newFake(t, func(n int, a asked, w *stream) { w.w.WriteHeader(http.StatusBadGateway) })
	if _, _, err = f.server().Summarize(context.Background(), f.work(talk(20, 10))); failCode(err) != FailServer || len(f.requests()) != 1 {
		t.Fatalf("%v, %d requests", err, len(f.requests()))
	}
}

func TestAServerThatThinksUpToTheLimit(t *testing.T) {
	f := newFake(t, func(n int, a asked, w *stream) {
		if a.MaxTokens > 0 {
			w.text("<think>let me see")
			w.end("length")
			return
		}
		w.text("<think>let me see</think>" + simple("Good", a))
		w.end("stop")
	})
	s, st, err := f.server().Summarize(context.Background(), f.work(talk(20, 10)))
	if err != nil || s.Title != "Good" || st.Attempt != 2 || st.Parts != 1 {
		t.Fatalf("%+v %+v %v", s, st, err)
	}
	f = newFake(t, func(n int, a asked, w *stream) {
		if n == 1 {
			w.whole("no")
			return
		}
		if a.MaxTokens != AnswerTokens {
			t.Errorf("the limit is gone after an answer that was not cut off: %d", a.MaxTokens)
		}
		w.whole(simple("Good", a))
	})
	if _, _, err := f.server().Summarize(context.Background(), f.work(talk(20, 10))); err != nil {
		t.Fatal(err)
	}
	f = newFake(t, func(n int, a asked, w *stream) {
		if a.MaxTokens != AnswerTokens {
			t.Errorf("the engine was asked without a limit")
		}
		if n == 1 {
			w.progress(500)
			w.end("length")
			return
		}
		w.whole(simple("Good", a))
	})
	if _, _, err := f.engine().Summarize(context.Background(), f.work(talk(20, 10))); err != nil {
		t.Fatal(err)
	}
}

func TestAServerThatSaysTheTextIsTooLong(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
		code   string
		asks   int
	}{
		{400, `{"error":{"code":"context_length_exceeded","message":"x"}}`, FailWindow, 1},
		{400, `{"error":{"type":"exceed_context_size_error","n_prompt_tokens":30000}}`, FailWindow, 1},
		{413, `This model's Maximum Context length is 4096 tokens`, FailWindow, 1},
		{400, `the request exceeds the CONTEXT WINDOW`, FailWindow, 1},
		{400, `response_format is not supported`, FailServer, 2},
		{413, `too large`, FailServer, 1},
		{500, `context window`, FailServer, 1},
	} {
		f := newFake(t, func(n int, a asked, w *stream) {
			w.w.WriteHeader(c.status)
			fmt.Fprint(w.w, c.body)
		})
		_, _, err := f.server().Summarize(context.Background(), f.work(talk(20, 10)))
		if failCode(err) != c.code || len(f.requests()) != c.asks {
			t.Errorf("%d %s: %v after %d requests", c.status, c.body, err, len(f.requests()))
		}
		if strings.Contains(fmt.Sprint(err), "4096") || strings.Contains(strings.Join(f.logs, " "), "4096") {
			t.Errorf("the body of the answer is in the error or the log: %v", err)
		}
	}
}

func TestAServerThatReadOnlyAPart(t *testing.T) {
	lines := talk(400, 10)
	want := RateOf(Body(lines)).Tokens(len([]rune(Body(lines))))
	for read, code := range map[int]string{want/2 - 1: FailWindow, want/2 + 1: "<nil>", 0: "<nil>"} {
		f := newFake(t, func(n int, a asked, w *stream) {
			w.read = read
			w.text(simple("Good", a))
			w.end("stop")
		})
		s, _, err := f.server().Summarize(context.Background(), f.work(lines))
		if failCode(err) != code {
			t.Errorf("%d of %d tokens: %v", read, want, err)
		}
		if code == FailWindow && !s.Empty() {
			t.Errorf("a summary of a part is given: %+v", s)
		}
	}
}

func TestSilence(t *testing.T) {
	silent := func(n int, a asked, w *stream) { w.progress(500); <-w.gone }
	f := newFake(t, silent)
	e := f.engine()
	e.Quiet = 150 * time.Millisecond
	if _, _, err := e.Summarize(context.Background(), f.work(talk(20, 10))); failCode(err) != FailTimeout || len(f.requests()) != 1 {
		t.Fatalf("%v, %d requests", err, len(f.requests()))
	}
	f = newFake(t, silent)
	e = f.server()
	e.Limit = 150 * time.Millisecond
	if _, _, err := e.Summarize(context.Background(), f.work(talk(20, 10))); failCode(err) != FailTimeout {
		t.Fatalf("%v", err)
	}
	f = newFake(t, func(n int, a asked, w *stream) {
		for i := 0; i < 8; i++ {
			w.progress(500)
			time.Sleep(100 * time.Millisecond)
		}
		w.whole(simple("Slow", a))
	})
	e = f.engine()
	e.Quiet = 400 * time.Millisecond
	if s, _, err := e.Summarize(context.Background(), f.work(talk(20, 10))); err != nil || s.Title != "Slow" {
		t.Fatalf("slow but not silent: %+v %v", s, err)
	}
}

func TestStopWhileReadingAndWriting(t *testing.T) {
	for _, stage := range []string{StageRead, StageWrite} {
		ctx, cancel := context.WithCancel(context.Background())
		f := newFake(t, func(n int, a asked, w *stream) {
			w.progress(500)
			if stage == StageWrite {
				w.text(`{"title": "x`)
			}
			<-w.gone
		})
		work := f.work(talk(20, 10))
		work.Stage = func(s string, part, parts int) {
			if s == stage {
				time.AfterFunc(50*time.Millisecond, cancel)
			}
		}
		started := time.Now()
		_, _, err := f.engine().Summarize(ctx, work)
		if !errors.Is(err, context.Canceled) || time.Since(started) > 5*time.Second || len(f.requests()) != 1 {
			t.Errorf("%s: %v after %v, %d requests", stage, err, time.Since(started), len(f.requests()))
		}
		cancel()
	}
}

func TestAnEngineThatIsGone(t *testing.T) {
	f := newFake(t, func(n int, a asked, w *stream) {
		w.progress(500)
		w.text(`{"title": "x`)
		panic(http.ErrAbortHandler)
	})
	if _, _, err := f.engine().Summarize(context.Background(), f.work(talk(20, 10))); failCode(err) != FailEngine {
		t.Fatalf("broken off: %v", err)
	}
	e := f.engine()
	f.Close()
	if _, _, err := e.Summarize(context.Background(), f.work(talk(20, 10))); failCode(err) != FailEngine {
		t.Fatalf("closed: %v", err)
	}
	if _, _, err := e.Summarize(context.Background(), Work{Lang: "ru"}); failCode(err) != FailEmpty {
		t.Fatalf("no lines: %v", err)
	}
	if _, _, err := e.Summarize(context.Background(), Work{Lang: "xx", Lines: talk(2, 1)}); err == nil {
		t.Fatal("an unknown language")
	}
}

func TestUnusableTitlesAndRepetitions(t *testing.T) {
	for title, want := range map[string]bool{
		"": true, " -- ": true, "Projekt projekt, Projekt": true, "a b a b a": true, "a b a b a b": false, "Plan plan": false, "Budget": false, "Итоги, итоги и итоги": true,
	} {
		if Unusable(title) != want {
			t.Errorf("%q: %v", title, !want)
		}
	}
	for text, want := range map[string]bool{
		strings.Repeat("ab ", 80):                                      true,
		strings.Repeat("ab ", 79):                                      false,
		"x" + strings.Repeat("слово и слово, ", 20):                    true,
		strings.Repeat(" ", 240):                                       true,
		strings.Repeat("0123456789abcdefghijklmnopqrstuvwxyzABCDE", 8): false,
		strings.Repeat("ab ", 100) + "end":                             false,
	} {
		if looping(text) != want {
			t.Errorf("%.20q of %d: %v", text, len(text), !want)
		}
	}
}

func TestTheLimitsOfTheLists(t *testing.T) {
	lines := talk(100, 10)
	many := func(key string, n int) []entry {
		var out []entry
		for i := 0; i < n; i++ {
			out = append(out, entry{"name": fmt.Sprint("n", i), key: fmt.Sprint("text ", i), "at": lines[n-1-i].Clock})
		}
		return out
	}
	s, _, ok := check(answerText("x", many("text", 30), many("text", 30), nil, nil), lines)
	if !ok || len(s.Topics) != maxTopics || len(s.Decided) != maxDecided {
		t.Fatalf("%d %d", len(s.Topics), len(s.Decided))
	}
	if s.Topics[0].Text != "text 24" || s.Decided[0].Text != "text 14" {
		t.Fatalf("not in the order of time after the cut: %s, %s", s.Topics[0].Text, s.Decided[0].Text)
	}
	s, _, _ = check(answerText("x", nil, nil, many("what", 30), nil), lines)
	if len(s.Todo) != maxTodo {
		t.Fatalf("%d", len(s.Todo))
	}
	s, _, _ = check(answerText("x", nil, nil, nil, many("text", 30)), lines)
	if len(s.Open) != maxOpen {
		t.Fatalf("%d", len(s.Open))
	}
}
