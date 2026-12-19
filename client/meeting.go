package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"holdtotype/internal/evqueue"
	"holdtotype/internal/meeting"
	"holdtotype/internal/subtitles"
	"holdtotype/internal/trmodel"
)

const (
	meetModelID   = "gemma-4-e4b"
	meetFreeMB    = 3585
	meetPoll      = 300 * time.Millisecond
	meetEndWait   = 5 * time.Second
	meetMemWait   = 5 * time.Second
	meetMemRecent = 10 * time.Second

	meetFailModel    = "model"
	meetFailCard     = "card"
	meetFailGone     = "gone"
	meetFailBusy     = "busy"
	meetFailNoServer = "noserver"
	meetFailStopped  = "stopped"
)

type meetings struct {
	q     meeting.Queue
	store meeting.Store
	once  sync.Once
	drive sync.Mutex

	gate  sync.Mutex
	srv   *llamaServer
	local atomic.Bool
	holds atomic.Int32
	quit  atomic.Bool
	freed atomic.Int64
}

type meetState struct {
	Rev    int               `json:"rev"`
	Work   []meeting.Job     `json:"work"`
	Errs   map[string]string `json:"errs"`
	Server bool              `json:"server"`
	Bin    bool              `json:"bin"`
}

func validMeetingLang(lang string) bool { return lang == "" || meeting.Known(lang) }

func meetLanguage(cfg *Config) string {
	if cfg.MeetingLanguage != "" && meeting.Known(cfg.MeetingLanguage) {
		return cfg.MeetingLanguage
	}
	if l := uiLanguageNow(cfg); meeting.Known(l) {
		return l
	}
	return "en"
}

func meetByServer(cfg *Config) bool {
	return cfg.SubtitlesTranslator == subtitles.ChoiceServer && postAPISet(cfg)
}

func meetModel() trmodel.Model {
	m, _ := trmodel.ByID(meetModelID)
	return m
}

func (a *App) meetStore() *meeting.Store {
	a.meet.once.Do(func() { a.meet.store.Dir = subtitles.Folder })
	return &a.meet.store
}

func (a *App) meetState(cfg *Config) meetState {
	q := &a.meet.q
	return meetState{Rev: q.Rev(), Work: q.Work(), Errs: q.Errors(), Server: meetByServer(cfg), Bin: meetBin()}
}

func (a *App) meetRunsNow() []*subRun {
	a.subMu.Lock()
	defer a.subMu.Unlock()
	runs := append([]*subRun(nil), a.subEnding...)
	if a.sub != nil {
		runs = append(runs, a.sub)
	}
	return runs
}

func (a *App) meetOnNow() []string {
	var ids []string
	for _, r := range a.meetRunsNow() {
		ids = append(ids, meeting.StampOf(r.started))
	}
	return ids
}

func (a *App) meetBlocked() bool {
	if a.meet.holds.Load() > 0 || a.gpuEng.live() != nil || a.gpuEng.starting() {
		return true
	}
	runs := a.meetRunsNow()
	if len(runs) == 0 {
		return false
	}
	cfg := a.snapshot()
	if translationSource(cfg).kind != editorQuality {
		return false
	}
	for _, r := range runs {
		if t := r.target(); t != nil && translationTarget(cfg, t) != "" {
			return true
		}
	}
	return false
}

func (a *App) meetCan(cfg *Config) string {
	if meetByServer(cfg) {
		return ""
	}
	m := meetModel()
	if !cardFor(m).fits {
		return meetFailCard
	}
	switch trModelRowOf(a, m, "").State {
	case "ready", "downloading", "checking":
		return ""
	}
	return meetFailModel
}

func (a *App) meetAdd(id string, again bool) string {
	if _, err := a.meetStore().Load(id); err != nil {
		return meetFailGone
	}
	if code := a.meetCan(a.snapshot()); code != "" {
		return code
	}
	added, drive := a.meet.q.Add(meeting.Job{ID: id, Again: again})
	if added {
		log.Printf("meetings: %s waits for its summary", id)
	}
	if drive {
		go a.meetDrive()
	}
	return ""
}

func (a *App) meetStop(id string) {
	if a.meet.q.Stop(id) {
		log.Printf("meetings: the summary of %s is stopped by the user", id)
	}
}

func (a *App) meetDrive() {
	m := &a.meet
	m.drive.Lock()
	defer m.drive.Unlock()
	for !m.quit.Load() {
		job, ok := m.q.Front()
		if !ok {
			a.meetStopEngine()
			if m.q.Idle() {
				return
			}
			continue
		}
		cfg := a.snapshot()
		server := meetByServer(cfg)
		if code := a.meetCan(cfg); code != "" {
			log.Printf("meetings: no summary of %s: %s", job.ID, code)
			m.q.Drop(job.ID, code)
			continue
		}
		if server {
			a.meetStopEngine()
		} else if trModelRowOf(a, meetModel(), "").State != "ready" {
			m.q.Hold(job.ID, meeting.StageModel)
			time.Sleep(meetPoll)
			continue
		} else if a.meetBlocked() {
			m.q.Hold(job.ID, meeting.StageSubs)
			time.Sleep(meetPoll)
			continue
		}
		a.meetRun(job.ID, cfg, server)
	}
	a.meetStopEngine()
}

func (a *App) meetRun(id string, cfg *Config, server bool) {
	m := &a.meet
	m.gate.Lock()
	m.local.Store(!server)
	ctx, job, ok := m.q.Start(context.Background(), id)
	m.gate.Unlock()
	if !ok {
		return
	}
	code := a.meetWrite(ctx, job, cfg, server)
	out := m.q.Finish(id, code)
	m.gate.Lock()
	m.local.Store(false)
	m.gate.Unlock()
	switch out {
	case meeting.Failed:
		if code != meeting.FailEmpty && code != meeting.FailFile {
			a.meetStopEngine()
		}
	case meeting.Yielded:
		a.meetStopEngine()
		log.Printf("meetings: the summary of %s is put off, it starts again when the graphics card is free", id)
	case meeting.Stopped:
		if code == "" {
			m.q.Touch()
		}
	}
}

func meetCode(err error, server bool) string {
	var f *meeting.Fail
	if !errors.As(err, &f) {
		if errors.Is(err, context.Canceled) {
			return meetFailStopped
		}
		return asQualityFail(err).code
	}
	switch {
	case server && f.Code == meeting.FailTimeout:
		return meetFailNoServer
	case f.Code == meeting.FailServer && f.Status > 0:
		return fmt.Sprintf("%s:%d", meeting.FailServer, f.Status)
	case f.Code == meeting.FailServer:
		return meetFailNoServer
	case f.Code == meeting.FailEngine:
		return "crash"
	}
	return f.Code
}

func (a *App) meetWrite(ctx context.Context, job meeting.Job, cfg *Config, server bool) string {
	id := job.ID
	failed := func(err error) string {
		code := meetCode(err, server)
		if code != meetFailStopped {
			log.Printf("meetings: no summary of %s (%s): %.300s", id, code, oneLogLine(logText(err)))
		}
		return code
	}
	mt, err := a.meetStore().Load(id)
	if err != nil {
		return failed(&meeting.Fail{Code: meeting.FailEmpty, Detail: "the files of the meeting cannot be read"})
	}
	lines, lang := mt.Source(), meetLanguage(cfg)
	eng := &meeting.Engine{Server: server, Client: &http.Client{}}
	by := ""
	if server {
		key, kerr := unprotectKey(cfg.PostAPIKey)
		if kerr != nil {
			return failed(&meeting.Fail{Code: meeting.FailServer, Detail: "the key of the server cannot be read"})
		}
		eng.URL, eng.Key, eng.Model = cfg.PostAPIURL, key, strings.TrimSpace(cfg.PostAPIModel)
		by = postAPIName(cfg)
	} else {
		model := meetModel()
		loading := time.Now()
		srv, serr := a.meetEngine(ctx, cfg, model)
		if serr != nil {
			return failed(serr)
		}
		log.Printf("meetings: the engine is ready after %.1f s", time.Since(loading).Seconds())
		eng.URL, eng.Key = srv.baseURL, llmAPIKey
		by = model.Name
	}
	about, _ := meeting.Estimate(lines)(meeting.Body(lines))
	log.Printf("meetings: the summary of %s starts: %s, into %s, context %d, %d line(s), at most %d tokens, again %v", id, by, lang, meeting.ContextTokens, len(lines), about, job.Again)
	started := time.Now()
	sum, st, err := eng.Summarize(ctx, meeting.Work{
		Lines: lines, Lang: lang, Again: job.Again,
		Stage: func(stage string, part, parts int) { a.meet.q.Stage(id, stage, part, parts) },
		Logf:  func(format string, args ...any) { log.Printf("meetings: "+format, args...) },
	})
	if err != nil {
		return failed(err)
	}
	sum.By = by
	disk := meeting.Disk{}
	if meetBin() {
		disk.Recycle = recycleFiles
	}
	path, err := disk.WriteSummary(a.meetStore().Dir, id, sum)
	if err != nil {
		return failed(&meeting.Fail{Code: meeting.FailFile, Detail: err.Error()})
	}
	log.Printf("meetings: the summary of %s is written to %s in %.1f s: %d part(s), %d request(s), attempt %d, %d tokens read in %.1f s, %d written in %.1f s, %d topic(s), %d decided, %d to do, %d open, %d topic(s) from the ends of parts, %d time(s) moved, %d lost",
		id, filepath.Base(path), time.Since(started).Seconds(), st.Parts, st.Requests, st.Attempt, st.Read, st.ReadTime.Seconds(), st.Written, st.WriteFor.Seconds(),
		len(sum.Topics), len(sum.Decided), len(sum.Todo), len(sum.Open), st.Rest, st.Moved, st.Lost)
	return ""
}

func oneLogLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func waitGPUMemory(ctx context.Context, wait time.Duration, prepare func() (engineSpec, error)) (engineSpec, error) {
	deadline := time.Now().Add(wait)
	for {
		spec, err := prepare()
		var f *qualityFail
		if err == nil || !errors.As(err, &f) || f.code != "memory" || !time.Now().Before(deadline) {
			return spec, err
		}
		select {
		case <-ctx.Done():
			return engineSpec{}, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (a *App) meetEngine(ctx context.Context, cfg *Config, model trmodel.Model) (*llamaServer, error) {
	m := &a.meet
	m.gate.Lock()
	srv := m.srv
	m.gate.Unlock()
	if srv != nil && srv.alive() {
		return srv, nil
	}
	a.meetStopEngine()
	spec, err := waitGPUMemory(ctx, meetMemWait, func() (engineSpec, error) {
		return gpuEngineWith(cfg, model, filepath.Join("models", model.File), gpuWant{context: meeting.ContextTokens, freeMB: meetFreeMB, port: cfg.MeetingPort})
	})
	if err != nil {
		return nil, err
	}
	waitPortFree(spec.port, portFreeWait)

	m.gate.Lock()
	if ctx.Err() == nil && a.meetBlocked() {
		m.q.Yield()
	}
	if ctx.Err() != nil || m.quit.Load() {
		m.gate.Unlock()
		return nil, context.Canceled
	}
	log.Printf("meetings: starting %s on port %d with a context of %d", spec.label, spec.port, meeting.ContextTokens)
	srv, err = startLlamaServer(spec, logFile)
	if err == nil {
		m.srv = srv
	}
	m.gate.Unlock()
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(spec.wait)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !srv.alive() {
			return nil, fmt.Errorf("%s %w", spec.label, errEngineExited)
		}
		resp, herr := healthClient.Get(srv.baseURL + "/health")
		if herr == nil {
			ok := resp.StatusCode == http.StatusOK
			resp.Body.Close()
			if ok {
				return srv, nil
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(400 * time.Millisecond):
		}
	}
	return nil, fmt.Errorf("%s %w: nothing within %s", spec.label, errEngineTimeout, spec.wait)
}

func (a *App) meetKill() *llamaServer {
	srv := a.meet.srv
	a.meet.srv = nil
	if srv != nil {
		srv.stop()
	}
	return srv
}

func (a *App) meetWaitEnd(srv *llamaServer) {
	if srv == nil {
		return
	}
	started := time.Now()
	for srv.alive() && time.Since(started) < meetEndWait {
		time.Sleep(20 * time.Millisecond)
	}
	a.meet.freed.Store(time.Now().UnixNano())
	if srv.alive() {
		log.Printf("meetings: the engine did not end within %.0f s", meetEndWait.Seconds())
		return
	}
	log.Printf("meetings: the engine ended after %.1f s, the graphics card memory is free again", time.Since(started).Seconds())
}

func (a *App) meetStopEngine() {
	a.meet.gate.Lock()
	srv := a.meetKill()
	a.meet.gate.Unlock()
	a.meetWaitEnd(srv)
}

func (a *App) meetYield(why string) {
	m := &a.meet
	m.gate.Lock()
	id := ""
	if m.local.Load() {
		id, _ = m.q.Yield()
	}
	srv := a.meetKill()
	m.gate.Unlock()
	if id != "" {
		log.Printf("meetings: the summary of %s gives way: %s", id, why)
	}
	a.meetWaitEnd(srv)
}

func (a *App) meetGiveUpModel() func() {
	a.meet.holds.Add(1)
	a.meetYield("its model is being deleted")
	return func() { a.meet.holds.Add(-1) }
}

func (a *App) meetClose() {
	a.meet.quit.Store(true)
	a.meet.q.Yield()
	a.meetStopEngine()
}

func (a *App) qualityEngine(cfg *Config) (engineSpec, error) {
	a.meetYield("the subtitles need the graphics card")
	if freed := a.meet.freed.Load(); freed == 0 || time.Since(time.Unix(0, freed)) > meetMemRecent {
		return gpuEngine(cfg)
	}
	return waitGPUMemory(context.Background(), meetMemWait, func() (engineSpec, error) { return gpuEngine(cfg) })
}

func (a *App) meetAfterRun(r *subRun) {
	<-r.done()
	id := meeting.StampOf(r.started)
	if !r.saved {
		return
	}
	on := func() bool {
		for _, x := range a.meetRunsNow() {
			if x == r {
				return true
			}
		}
		return false
	}
	for end := time.Now().Add(meetEndWait); on() && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
	a.meet.q.Touch()
	cfg := a.snapshot()
	if !cfg.MeetingAuto || a.meet.quit.Load() {
		return
	}
	mt, err := a.meetStore().Load(id)
	if err != nil || mt.Seconds < meeting.AutoSeconds {
		log.Printf("meetings: %s is too short for a summary by itself", id)
		return
	}
	if code := a.meetAdd(id, false); code != "" {
		log.Printf("meetings: no summary of %s by itself: %s", id, code)
	}
}

type meetRow struct {
	ID      string `json:"id"`
	At      int64  `json:"at"`
	Minutes int    `json:"minutes"`
	Title   string `json:"title"`
	Brief   string `json:"brief"`
	Decided int    `json:"decided"`
	Todo    int    `json:"todo"`
	Open    int    `json:"open"`
	First   string `json:"first"`
	Sum     bool   `json:"sum"`
}

func (a *App) meetListJSON(query string) string {
	rev := a.meet.q.Rev()
	list, total, err := a.meetStore().List(query, a.meetOnNow()...)
	if err != nil {
		log.Printf("meetings: the list cannot be read: %v", err)
	}
	rows := make([]meetRow, 0, len(list))
	for _, x := range list {
		rows = append(rows, meetRow{ID: x.ID, At: x.At.UnixMilli(), Minutes: meeting.Minutes(x.Seconds), Title: x.Title, Brief: x.Brief,
			Decided: x.Decided, Todo: x.Todo, Open: x.Open, First: x.First, Sum: x.Sum})
	}
	out, _ := json.Marshal(map[string]any{"rev": rev, "total": total, "items": rows})
	return string(out)
}

type meetItem struct {
	Text string `json:"text"`
	At   int    `json:"at"`
}

type meetTask struct {
	Text string `json:"text"`
	By   string `json:"by"`
	At   int    `json:"at"`
}

type meetTopic struct {
	Name string `json:"name"`
	Text string `json:"text"`
	At   int    `json:"at"`
}

type meetSum struct {
	Title   string      `json:"title"`
	Brief   string      `json:"brief"`
	Lang    string      `json:"lang"`
	By      string      `json:"by"`
	Decided []meetItem  `json:"decided"`
	Todo    []meetTask  `json:"todo"`
	Open    []meetItem  `json:"open"`
	Topics  []meetTopic `json:"topics"`
}

type meetVersion struct {
	Kind  string   `json:"kind"`
	Lang  string   `json:"lang"`
	Lines [][2]any `json:"lines"`
}

type meetOut struct {
	ID       string        `json:"id"`
	At       int64         `json:"at"`
	Minutes  int           `json:"minutes"`
	Sum      *meetSum      `json:"sum"`
	Versions []meetVersion `json:"versions"`
}

func meetItems(list []meeting.Item) []meetItem {
	out := make([]meetItem, 0, len(list))
	for _, x := range list {
		out = append(out, meetItem{Text: x.Text, At: x.At})
	}
	return out
}

func meetSumOf(s *meeting.Summary) *meetSum {
	if s == nil {
		return nil
	}
	out := &meetSum{Title: s.Title, Brief: s.Brief, Lang: s.Lang, By: s.By, Decided: meetItems(s.Decided), Open: meetItems(s.Open),
		Todo: make([]meetTask, 0, len(s.Todo)), Topics: make([]meetTopic, 0, len(s.Topics))}
	for _, x := range s.Todo {
		out.Todo = append(out.Todo, meetTask{Text: x.Text, By: x.By(), At: x.At})
	}
	for _, x := range s.Topics {
		out.Topics = append(out.Topics, meetTopic{Name: x.Name, Text: x.Text, At: x.At})
	}
	return out
}

func (a *App) meetJSON(id string) string {
	m, err := a.meetStore().Load(id)
	if err != nil {
		return "null"
	}
	out := meetOut{ID: m.ID, At: m.At.UnixMilli(), Minutes: meeting.Minutes(m.Seconds), Sum: meetSumOf(m.Summary), Versions: []meetVersion{}}
	for _, v := range m.Versions {
		lines := make([][2]any, 0, len(v.Lines))
		for _, l := range v.Lines {
			lines = append(lines, [2]any{l.At, l.Text})
		}
		out.Versions = append(out.Versions, meetVersion{Kind: v.Kind, Lang: v.Lang, Lines: lines})
	}
	raw, _ := json.Marshal(out)
	return string(raw)
}

func (a *App) meetOpen(id, kind string) bool {
	path, err := a.meetStore().FileFor(id, kind)
	if err != nil {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	shellOpenURL(abs)
	return true
}

func (a *App) meetDelete(id string) string {
	if a.meet.q.Busy(id) {
		return meetFailBusy
	}
	for _, on := range a.meetOnNow() {
		if on == id {
			return meetFailBusy
		}
	}
	paths, err := a.meetStore().PathsOf(id)
	if err != nil || len(paths) == 0 {
		return meetFailGone
	}
	remove, where := recycleFiles, "went to the Recycle Bin"
	if !meetBin() {
		remove, where = removeFiles, "is deleted for good, the drive has no Recycle Bin"
	}
	if err := remove(paths); err != nil {
		log.Printf("meetings: %s was not deleted: %v", id, err)
		a.meet.q.Touch()
		return humanError(err)
	}
	a.meet.q.Forget(id)
	a.meet.q.Touch()
	log.Printf("meetings: %s %s, %d file(s)", id, where, len(paths))
	return ""
}

var meetBin = sync.OnceValue(func() bool { return hasRecycleBin(subtitles.Folder) })

func hasRecycleBin(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	p, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return false
	}
	root := make([]uint16, len(abs)+windows.MAX_PATH)
	if err := windows.GetVolumePathName(p, &root[0], uint32(len(root))); err != nil {
		vol, verr := windows.UTF16FromString(filepath.VolumeName(abs) + `\`)
		if verr != nil {
			return false
		}
		root = vol
	}
	return windows.GetDriveType(&root[0]) == windows.DRIVE_FIXED
}

func removeFiles(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

type shFileOp struct {
	hwnd     uintptr
	fn       uint32
	from     *uint16
	to       *uint16
	flags    uint16
	aborted  int32
	mappings uintptr
	title    *uint16
}

const (
	shDelete         = 3
	shSilent         = 0x0004
	shNoConfirmation = 0x0010
	shAllowUndo      = 0x0040
	shNoErrorUI      = 0x0400
)

var procSHFileOperationW = shell32.NewProc("SHFileOperationW")

func recycleFiles(paths []string) error {
	var from []uint16
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		u, err := windows.UTF16FromString(abs)
		if err != nil {
			return err
		}
		from = append(from, u...)
	}
	if len(from) == 0 {
		return nil
	}
	from = append(from, 0)
	op := shFileOp{fn: shDelete, from: &from[0], flags: shAllowUndo | shNoConfirmation | shSilent | shNoErrorUI}
	r, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return fmt.Errorf("the Recycle Bin did not take the files (code 0x%X)", r)
	}
	if op.aborted != 0 {
		return errors.New("the Recycle Bin did not take all the files")
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return errors.New("a file is still there after moving it to the Recycle Bin")
		}
	}
	return nil
}

func runMeetCheck(args []string) {
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Printf("config: %v", err)
		return
	}
	cfg.MeetingAuto = false
	app := &App{cfg: cfg, enabled: true, evq: evqueue.New[ptEvent](8)}
	what := ""
	if len(args) > 0 {
		what = args[0]
	}
	switch {
	case what == "list":
		list, total, err := app.meetStore().List("")
		if err != nil {
			log.Printf("meetcheck: %v", err)
			return
		}
		for _, x := range list {
			files, _ := app.meetStore().Files(x.ID)
			var kinds []string
			for _, f := range files {
				kinds = append(kinds, strings.TrimSuffix(f.Kind+"_"+f.Lang, "_"))
			}
			log.Printf("meetcheck: %s, %d s, %s, summary %v", x.ID, x.Seconds, strings.Join(kinds, " "), x.Sum)
		}
		log.Printf("meetcheck: %d meeting(s)", total)
	case what == "make" && len(args) >= 2:
		if len(args) > 2 {
			if !meeting.Known(args[2]) {
				log.Printf("meetcheck: unknown language %q", args[2])
				return
			}
			cfg.MeetingLanguage = args[2]
		}
		app.meetCheckMake(args[1], nil)
	case what == "two" && len(args) >= 3:
		app.meetCheckTwo(args[1], args[2])
	case what == "stop" && len(args) >= 2:
		app.meetCheckStop(args[1])
	case what == "race" && len(args) >= 3:
		if !strings.HasSuffix(strings.ToLower(args[2]), ".wav") {
			log.Printf("meetcheck: race needs a .wav file, the sound of the computer is never used")
			return
		}
		sound, err := openWavSound(args[2])
		if err != nil {
			log.Printf("meetcheck: the file %s cannot be used: %v", args[2], err)
			return
		}
		cfg.SubtitlesTranslator = subtitles.ChoiceQuality
		cfg.SubtitlesTranslateOn = true
		if subtitles.LanguageName(cfg.SubtitlesTranslate) == "" {
			cfg.SubtitlesTranslate = "ru"
		}
		cfg.SubtitlesSave = false
		app.meetCheckMake(args[1], sound)
	case what == "after" && len(args) >= 2:
		if !strings.HasSuffix(strings.ToLower(args[1]), ".wav") {
			log.Printf("meetcheck: after needs a .wav file, the sound of the computer is never used")
			return
		}
		sound, err := openWavSound(args[1])
		if err != nil {
			log.Printf("meetcheck: the file %s cannot be used: %v", args[1], err)
			return
		}
		cfg.SubtitlesTranslator = subtitles.ChoiceQuality
		cfg.SubtitlesTranslateOn = true
		cfg.SubtitlesTranslate = "ru"
		cfg.SubtitlesSave = true
		cfg.MeetingAuto = true
		app.meetCheckAfter(sound)
	default:
		log.Printf("meetcheck: needs list, make <id> [language], two <id> <id>, stop <id>, race <id> <file.wav> or after <file.wav>")
	}
}

func (a *App) meetCheckRace(sound *wavSound) {
	sound.mu.Lock()
	sound.start = time.Now()
	sound.mu.Unlock()
	r, err := startSubtitlesRun(a, a.snapshot(), subOptions{sound: sound})
	if err != nil {
		log.Printf("meetcheck: the subtitles did not start: %s", logText(err))
		return
	}
	a.subMu.Lock()
	a.sub = r
	a.subMu.Unlock()
	started := time.Now()
	for end := started.Add(time.Duration(sound.seconds()*float64(time.Second)) + 2*time.Second); time.Now().Before(end) && !r.ended(); {
		time.Sleep(100 * time.Millisecond)
	}
	if f := qualityDown(); f != nil {
		log.Printf("meetcheck: the translator of the subtitles did not start (%s)", f.code)
	} else {
		log.Printf("meetcheck: the translator of the subtitles is alive: %v, the engine of the summary is alive: %v", a.gpuEng.live() != nil, a.meetEngineAlive())
	}
	r.stop("the check time is over", subStopDrain)
	<-r.done()
	a.subMu.Lock()
	a.sub = nil
	a.subMu.Unlock()
	log.Printf("meetcheck: the subtitles ended after %.1f s", time.Since(started).Seconds())
}

func (a *App) meetCheckAfter(sound *wavSound) {
	sound.mu.Lock()
	sound.start = time.Now()
	sound.mu.Unlock()
	decided := make(chan struct{})
	a.subMu.Lock()
	r, err := startSubtitlesRun(a, a.snapshot(), subOptions{sound: sound, onEnd: func(r *subRun) {
		a.subMu.Lock()
		if a.sub == r {
			a.sub = nil
		}
		a.subMu.Unlock()
		go func() {
			defer close(decided)
			a.meetAfterRun(r)
		}()
	}})
	if err != nil {
		a.subMu.Unlock()
		log.Printf("meetcheck: the subtitles did not start: %s", logText(err))
		return
	}
	a.sub = r
	a.subMu.Unlock()
	log.Printf("meetcheck: subtitles over %.1f s of sound from the file", sound.seconds())
	for end := time.Now().Add(time.Duration(sound.seconds()*float64(time.Second)) + 2*time.Second); time.Now().Before(end) && !r.ended(); {
		time.Sleep(100 * time.Millisecond)
	}
	if f := qualityDown(); f != nil {
		log.Printf("meetcheck: the translator of the subtitles did not start (%s)", f.code)
	} else {
		log.Printf("meetcheck: the translator of the subtitles is alive: %v, the engine of the summary is alive: %v", a.gpuEng.live() != nil, a.meetEngineAlive())
	}
	a.stopSubtitles("the check time is over", subStopDrain)
	<-decided
	started := time.Now()
	id := meeting.StampOf(r.started)
	if !a.meet.q.Busy(id) && a.meet.q.Errors()[id] == "" {
		if m, err := a.meetStore().Load(id); err == nil && m.Summary == nil {
			log.Printf("meetcheck: %s has no summary, %d s, %d version(s), an engine is alive: %v", id, m.Seconds, len(m.Versions), a.gpuEng.live() != nil || a.meetEngineAlive())
			return
		}
	}
	a.meetCheckWait(id, started, nil)
}

func (a *App) meetEngineAlive() bool {
	a.meet.gate.Lock()
	defer a.meet.gate.Unlock()
	return a.meet.srv != nil && a.meet.srv.alive()
}

func (a *App) meetCheckMake(id string, sound *wavSound) {
	started := time.Now()
	if code := a.meetAdd(id, false); code != "" {
		log.Printf("meetcheck: %s cannot be summed up: %s", id, code)
		return
	}
	a.meetCheckWait(id, started, sound)
}

func (a *App) meetCheckReads(id string) bool {
	for a.meet.q.Busy(id) {
		for _, j := range a.meet.q.Work() {
			if j.ID == id && j.Stage == meeting.StageRead {
				return true
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func (a *App) meetCheckTwo(first, second string) {
	started := time.Now()
	if code := a.meetAdd(first, false); code != "" {
		log.Printf("meetcheck: %s cannot be summed up: %s", first, code)
		return
	}
	if !a.meetCheckReads(first) {
		log.Printf("meetcheck: %s ended before the second could be added", first)
	}
	if code := a.meetAdd(second, false); code != "" {
		log.Printf("meetcheck: %s cannot be summed up: %s", second, code)
	}
	a.meetCheckWait(first, started, nil)
	a.meetCheckWait(second, started, nil)
}

func (a *App) meetCheckStop(id string) {
	if code := a.meetAdd(id, false); code != "" {
		log.Printf("meetcheck: %s cannot be summed up: %s", id, code)
		return
	}
	if !a.meetCheckReads(id) {
		log.Printf("meetcheck: %s ended before it could be stopped", id)
		return
	}
	time.Sleep(3 * time.Second)
	stopped := time.Now()
	a.meetStop(id)
	for a.meet.q.Busy(id) {
		time.Sleep(20 * time.Millisecond)
	}
	a.meet.drive.Lock()
	a.meet.drive.Unlock()
	m, err := a.meetStore().Load(id)
	log.Printf("meetcheck: stopped, over after %.1f s, read error %v, summary %v, failure %q, an engine is alive: %v",
		time.Since(stopped).Seconds(), err, err == nil && m.Summary != nil, a.meet.q.Errors()[id], a.meetEngineAlive())
}

func (a *App) meetCheckWait(id string, started time.Time, sound *wavSound) {
	seen := map[string]string{}
	reading := time.Time{}
	var race chan struct{}
	for a.meet.q.Busy(id) {
		for _, j := range a.meet.q.Work() {
			now := fmt.Sprintf("%s %d/%d", j.Stage, j.Part, j.Parts)
			if now != seen[j.ID] {
				seen[j.ID] = now
				log.Printf("meetcheck: %.1f s: %s %s", time.Since(started).Seconds(), j.ID, now)
			}
			if j.Stage == meeting.StageRead && reading.IsZero() {
				reading = time.Now()
			}
		}
		if sound != nil && race == nil && !reading.IsZero() && time.Since(reading) > 3*time.Second {
			race = make(chan struct{})
			go func() {
				defer close(race)
				a.meetCheckRace(sound)
			}()
		}
		time.Sleep(50 * time.Millisecond)
	}
	if race != nil {
		<-race
	} else if sound != nil {
		log.Printf("meetcheck: the summary ended before the subtitles could start")
	}
	a.meet.drive.Lock()
	a.meet.drive.Unlock()
	a.qualityShutdown()
	a.fastShutdown()
	if code := a.meet.q.Errors()[id]; code != "" {
		log.Printf("meetcheck: failed after %.1f s: %s", time.Since(started).Seconds(), code)
		return
	}
	m, err := a.meetStore().Load(id)
	if err != nil || m.Summary == nil {
		log.Printf("meetcheck: the file of the summary cannot be read back: %v", err)
		return
	}
	s := m.Summary
	placed := 0
	for _, x := range s.Topics {
		if x.At >= 0 {
			placed++
		}
	}
	log.Printf("meetcheck: done in %.1f s, read back: language %s, title %v, %d topic(s) (%d with a time), %d decided, %d to do, %d open, an engine is alive: %v",
		time.Since(started).Seconds(), s.Lang, s.Title != "", len(s.Topics), placed, len(s.Decided), len(s.Todo), len(s.Open), a.meetEngineAlive())
}
