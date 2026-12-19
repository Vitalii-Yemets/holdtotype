package meeting

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"holdtotype/internal/chatstream"
)

const (
	StageQueue = "queue"
	StageSubs  = "subs"
	StageModel = "model"
	StageLoad  = "load"
	StageRead  = "read"
	StageWrite = "write"

	FailEmpty   = "empty"
	FailFile    = "file"
	FailWindow  = "window"
	FailTimeout = "timeout"
	FailServer  = "server"
	FailEngine  = "engine"

	QuietLimit  = 3 * time.Minute
	ServerLimit = 15 * time.Minute

	maxAnswerBytes = 8 << 20
)

type Fail struct {
	Code   string
	Status int
	Detail string
}

func (f *Fail) Error() string {
	if f.Detail == "" {
		return f.Code
	}
	return f.Code + ": " + f.Detail
}

type Engine struct {
	URL    string
	Key    string
	Model  string
	Server bool
	Quiet  time.Duration
	Limit  time.Duration
	Client *http.Client
}

type Work struct {
	Lines []Line
	Lang  string
	Again bool
	Stage func(stage string, part, parts int)
	Logf  func(format string, args ...any)
}

type Stats struct {
	Parts    int
	Requests int
	Attempt  int
	Read     int
	Written  int
	ReadTime time.Duration
	WriteFor time.Duration
	Moved    int
	Lost     int
	Rest     int
}

const (
	endStop   = "stop"
	endLength = "length"
	endLoop   = "loop"
	endBig    = "big"
	endUntil  = "until"
)

var (
	errQuiet = errors.New("nothing came for too long")
	errLimit = errors.New("the whole time is over")
	errDone  = errors.New("enough was read")
)

type reply struct {
	text string
	end  string
}

type run struct {
	e     *Engine
	w     Work
	count Counter
	plain bool
	stats Stats
}

func (e *Engine) client() *http.Client {
	if e.Client != nil {
		return e.Client
	}
	return http.DefaultClient
}

func (e *Engine) post(ctx context.Context, path string, body any) (*http.Response, error) {
	raw, err := plainJSON(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(strings.TrimSpace(e.URL), "/")+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Close = true
	req.Header.Set("Content-Type", "application/json")
	if e.Key != "" {
		req.Header.Set("Authorization", "Bearer "+e.Key)
	}
	return e.client().Do(req)
}

func (e *Engine) failCode() string {
	if e.Server {
		return FailServer
	}
	return FailEngine
}

func (e *Engine) counter(ctx context.Context, lines []Line) Counter {
	if e.Server {
		return Estimate(lines)
	}
	return func(text string) (int, error) {
		tctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		resp, err := e.post(tctx, "/tokenize", object{{"content", text}})
		if err != nil {
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			return 0, &Fail{Code: FailEngine, Detail: "counting the tokens: " + err.Error()}
		}
		defer resp.Body.Close()
		var got struct {
			Tokens []json.RawMessage `json:"tokens"`
		}
		if resp.StatusCode != http.StatusOK {
			return 0, &Fail{Code: FailEngine, Status: resp.StatusCode, Detail: fmt.Sprintf("counting the tokens: HTTP %d", resp.StatusCode)}
		}
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			return 0, &Fail{Code: FailEngine, Detail: "counting the tokens: " + err.Error()}
		}
		return len(got.Tokens), nil
	}
}

type touching struct {
	r     io.Reader
	touch func()
}

func (t touching) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	if n > 0 {
		t.touch()
	}
	return n, err
}

func refusesSchema(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusUnprocessableEntity || status == http.StatusNotImplemented
}

var tooLongWords = []string{"context_length_exceeded", "exceed_context_size_error", "context length", "context window", "maximum context"}

func serverTooLong(status int, raw []byte) bool {
	if status != http.StatusBadRequest && status != http.StatusRequestEntityTooLarge {
		return false
	}
	if tooLong(raw) {
		return true
	}
	body := strings.ToLower(string(raw))
	for _, w := range tooLongWords {
		if strings.Contains(body, w) {
			return true
		}
	}
	return false
}

func tooLong(raw []byte) bool {
	var a struct {
		Error struct {
			Type   string `json:"type"`
			Prompt int    `json:"n_prompt_tokens"`
		} `json:"error"`
	}
	return json.Unmarshal(raw, &a) == nil && (a.Error.Prompt > 0 || a.Error.Type == "exceed_context_size_error")
}

func (r *run) ask(ctx context.Context, q question, until string, stage func(string)) (reply, error) {
	for {
		out, refused, err := r.askOnce(ctx, q, until, stage)
		if refused && r.e.Server && !r.plain {
			r.plain = true
			r.logf("the server refused the schema, asking without it")
			continue
		}
		return out, err
	}
}

func (r *run) askOnce(parent context.Context, q question, until string, stage func(string)) (reply, bool, error) {
	e := r.e
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	limit := e.Limit
	if limit <= 0 && e.Server {
		limit = ServerLimit
	}
	if limit > 0 {
		t := time.AfterFunc(limit, func() { cancel(errLimit) })
		defer t.Stop()
	}
	touch := func() {}
	if !e.Server {
		quiet := e.Quiet
		if quiet <= 0 {
			quiet = QuietLimit
		}
		t := time.AfterFunc(quiet, func() { cancel(errQuiet) })
		defer t.Stop()
		touch = func() { t.Reset(quiet) }
	}
	failed := func(err error) error {
		if parent.Err() != nil {
			return parent.Err()
		}
		if cause := context.Cause(ctx); errors.Is(cause, errQuiet) || errors.Is(cause, errLimit) {
			return &Fail{Code: FailTimeout, Detail: cause.Error()}
		}
		return &Fail{Code: e.failCode(), Detail: err.Error()}
	}

	path, body := "/v1/chat/completions", q.engineRequest()
	if e.Server {
		path, body = "/chat/completions", q.serverRequest(e.Model, r.plain)
	}
	started := time.Now()
	stage(StageRead)
	r.stats.Requests++
	resp, err := e.post(ctx, path, body)
	if err != nil {
		return reply{}, false, failed(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if parent.Err() != nil {
			return reply{}, false, parent.Err()
		}
		if !e.Server && tooLong(raw) {
			return reply{end: endBig}, false, nil
		}
		if e.Server && serverTooLong(resp.StatusCode, raw) {
			return reply{}, false, &Fail{Code: FailWindow, Status: resp.StatusCode, Detail: fmt.Sprintf("HTTP %d, the text is too long for the server", resp.StatusCode)}
		}
		return reply{}, refusesSchema(resp.StatusCode), &Fail{Code: e.failCode(), Status: resp.StatusCode, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}

	var out reply
	var firstText time.Time
	prompt, answer, over := 0, 0, false
	finish := func(end string) {
		out.end, over = end, true
		cancel(errDone)
	}
	onText := func(text string) {
		if over {
			return
		}
		if firstText.IsZero() {
			firstText = time.Now()
			stage(StageWrite)
		}
		out.text = text
		switch {
		case until != "" && strings.Contains(text, until):
			finish(endUntil)
		case looping(text):
			finish(endLoop)
		}
	}
	onInfo := func(i chatstream.Info) {
		if over {
			return
		}
		if i.Reading {
			prompt = i.Total
			if !e.Server && i.Total+q.limit > ContextTokens {
				finish(endBig)
			}
			return
		}
		prompt, answer = i.Prompt, i.Answer
	}
	text, end, err := chatstream.ReadInfo(touching{r: io.LimitReader(resp.Body, maxAnswerBytes), touch: touch}, onText, onInfo)
	if firstText.IsZero() {
		r.stats.ReadTime += time.Since(started)
	} else {
		r.stats.ReadTime += firstText.Sub(started)
		r.stats.WriteFor += time.Since(firstText)
	}
	r.stats.Read += prompt
	r.stats.Written += answer
	if parent.Err() != nil {
		return reply{}, false, parent.Err()
	}
	if over {
		return out, false, nil
	}
	if err != nil {
		if e.Server && !errors.Is(err, io.ErrUnexpectedEOF) {
			err = errors.New("the answer broke off or is an error of the server")
		}
		return reply{}, false, failed(err)
	}
	out.text, out.end = text, end
	if e.Server && prompt > 0 {
		want := RateOf(q.user).Tokens(len([]rune(q.user)))
		if prompt*2 < want {
			return reply{}, false, &Fail{Code: FailWindow, Detail: fmt.Sprintf("the server read %d tokens of about %d", prompt, want)}
		}
	}
	return out, false, nil
}

func (r *run) logf(format string, args ...any) {
	if r.w.Logf != nil {
		r.w.Logf(format, args...)
	}
}

func (r *run) temps() [2]float64 {
	if r.w.Again {
		return [2]float64{0.3, 0.3}
	}
	return [2]float64{0, 0.3}
}

func (r *run) twice(ctx context.Context, build func(temp float64) question, stage func(string), good func(string) bool) (string, float64, error) {
	var ends [2]string
	for i, temp := range r.temps() {
		q := build(temp)
		if r.e.Server && i > 0 && ends[0] == endLength {
			q.limit = 0
		}
		got, err := r.ask(ctx, q, "", stage)
		if err != nil {
			return "", temp, err
		}
		ends[i] = got.end
		if got.end == endBig {
			return endBig, temp, nil
		}
		if got.end != endLength && got.end != endLoop && good(got.text) {
			if i+1 > r.stats.Attempt {
				r.stats.Attempt = i + 1
			}
			return endStop, temp, nil
		}
		r.logf("attempt %d gave no summary, the answer ended with %q after %d characters", i+1, got.end, len([]rune(got.text)))
	}
	if ends[0] == endLength && ends[1] == endLength {
		return endBig, 0, nil
	}
	return ends[1], 0, &Fail{Code: FailEmpty, Detail: "two attempts gave no summary"}
}

func (r *run) part(ctx context.Context, lines []Line, stage func(string)) (Summary, string, error) {
	var s Summary
	var m moves
	end, temp, err := r.twice(ctx,
		func(temp float64) question { return partQuestion(r.w.Lang, lines, temp) }, stage,
		func(raw string) bool {
			var ok bool
			s, m, ok = check(raw, lines)
			return ok
		})
	if err != nil || end == endBig {
		return Summary{}, end, err
	}
	r.stats.Moved += m.moved
	r.stats.Lost += m.lost
	s, err = r.rest(ctx, lines, s, temp)
	return s, end, err
}

func (r *run) rest(ctx context.Context, lines []Line, s Summary, temp float64) (Summary, error) {
	tail := restOf(lines, s)
	if len(tail) == 0 {
		return s, nil
	}
	got, err := r.ask(ctx, partQuestion(r.w.Lang, tail, temp), restEnd, func(string) {})
	if ctx.Err() != nil {
		return s, ctx.Err()
	}
	if err != nil {
		r.logf("the rest of the part was not read: %v", err)
		return s, nil
	}
	if got.end == endLength || got.end == endLoop || got.end == endBig {
		r.logf("the rest of the part gave no topics, the answer ended with %q", got.end)
		return s, nil
	}
	more, m, _ := check(topicsOnly(got.text), tail)
	s, added := addTopics(s, more.Topics)
	r.stats.Moved += m.moved
	r.stats.Lost += m.lost
	r.stats.Rest += added
	return s, nil
}

func (r *run) all(ctx context.Context, parts [][]Line) ([]Summary, string, error) {
	done := make([]Summary, 0, len(parts))
	r.stats.Parts = len(parts)
	for i, p := range parts {
		n := i + 1
		s, end, err := r.part(ctx, p, func(stage string) { r.stage(stage, n, len(parts)) })
		if err != nil || end == endBig {
			return nil, end, err
		}
		done = append(done, s)
	}
	return done, endStop, nil
}

func (r *run) stage(stage string, part, parts int) {
	if r.w.Stage != nil {
		r.w.Stage(stage, part, parts)
	}
}

func (r *run) summarize(ctx context.Context) (Summary, error) {
	r.count = r.e.counter(ctx, r.w.Lines)
	least := 1
	var done []Summary
	for recut := false; ; recut = true {
		parts, err := Choose(r.w.Lines, r.count, least)
		if err != nil {
			return Summary{}, err
		}
		if len(parts) == 0 {
			return Summary{}, &Fail{Code: FailEmpty, Detail: "the text cannot be cut into parts that fit"}
		}
		got, end, err := r.all(ctx, parts)
		if err != nil {
			return Summary{}, err
		}
		if end != endBig {
			done = got
			break
		}
		if recut {
			return Summary{}, &Fail{Code: FailEmpty, Detail: "the parts do not fit after one more cut"}
		}
		least = len(parts) + 1
		r.logf("a part does not fit, cutting into %d parts", least)
	}
	out := done[0]
	if len(done) > 1 {
		out = joinParts(done)
	}
	if len(done) == 1 && !Unusable(out.Title) {
		return out, nil
	}
	var whole Summary
	_, _, err := r.twice(ctx,
		func(temp float64) question { return joinQuestion(r.w.Lang, done, temp) }, func(string) {},
		func(raw string) bool {
			s, ok := checkJoin(raw)
			whole = s
			return ok
		})
	if ctx.Err() != nil {
		return Summary{}, ctx.Err()
	}
	out.Title = ""
	if err != nil {
		r.logf("the title of the whole was not written: %v", err)
		return out, nil
	}
	if !Unusable(whole.Title) {
		out.Title = whole.Title
	}
	if len(done) > 1 && whole.Brief != "" {
		out.Brief = whole.Brief
	}
	return out, nil
}

func (e *Engine) Summarize(ctx context.Context, w Work) (Summary, Stats, error) {
	if !Known(w.Lang) {
		return Summary{}, Stats{}, fmt.Errorf("no such summary language: %q", w.Lang)
	}
	if len(w.Lines) == 0 {
		return Summary{}, Stats{}, &Fail{Code: FailEmpty, Detail: "the conversation has no lines"}
	}
	r := &run{e: e, w: w}
	out, err := r.summarize(ctx)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	out.Lang = w.Lang
	return out, r.stats, err
}
