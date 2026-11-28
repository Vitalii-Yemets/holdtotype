package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gen2brain/malgo"

	"holdtotype/internal/appname"
	"holdtotype/internal/listen"
	"holdtotype/internal/winaudio"
)

const (
	listenScanEvery = 500 * time.Millisecond
	listenProbeKeep = 10 * time.Minute
	micDeadAfter    = 3 * time.Second
)

type listenSys struct {
	mu    sync.Mutex
	micID string
	root  string
}

func (s *listenSys) mic() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.micID
}

func (s *listenSys) setMic(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.micID == id {
		return false
	}
	s.micID = id
	return true
}

func newListenSys(cfg *Config) *listenSys {
	return &listenSys{micID: cfg.MicDevice, root: winaudio.SystemRoot()}
}

func (s *listenSys) Self() uint32                        { return winaudio.Self() }
func (s *listenSys) Rule() listen.Rule                   { return listen.Rule{System: s.root} }
func (s *listenSys) Processes() (listen.Table, error)    { return winaudio.Processes() }
func (s *listenSys) Sessions() ([]listen.Session, error) { return winaudio.Sessions() }

func (s *listenSys) OpenProgram(pid uint32) (listen.Capture, error) {
	c, err := winaudio.OpenProcess(pid, sampleRate)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *listenSys) OpenWhole() (listen.Capture, error) {
	l, err := openLoopback()
	if err != nil {
		return nil, err
	}
	return &wholeCapture{l: l}, nil
}

func (s *listenSys) OpenMic() (listen.Capture, error) { return openMicCapture(s.mic()) }

type wholeCapture struct{ l *loopback }

func (w *wholeCapture) Take() []byte  { return w.l.take() }
func (w *wholeCapture) Alive() bool   { return w.l.running() }
func (w *wholeCapture) Close()        { w.l.close() }
func (w *wholeCapture) Reopen() error { return w.l.reopen() }

type micCapture struct {
	ctx *malgo.AllocatedContext
	dev *malgo.Device

	mu  sync.Mutex
	buf []byte
	max int

	opened   time.Time
	lastData atomic.Int64
	closed   atomic.Bool
}

func openMicCapture(deviceID string) (*micCapture, error) {
	ctx, err := malgo.InitContext([]malgo.Backend{malgo.BackendWasapi}, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("audio context: %w", err)
	}
	m := &micCapture{ctx: ctx, max: sampleRate * 2 * loopbackKeepSeconds}
	err = m.open(deviceID)
	if err != nil && deviceID != "" {
		log.Printf("listen: the microphone chosen for dictation cannot be opened (%v), the system default is tried", err)
		err = m.open("")
	}
	if err != nil {
		ctx.Uninit()
		ctx.Free()
		return nil, err
	}
	return m, nil
}

func (m *micCapture) open(deviceID string) error {
	cfg := malgo.DefaultDeviceConfig(malgo.Capture)
	cfg.Capture.Format = malgo.FormatS16
	cfg.Capture.Channels = 1
	cfg.SampleRate = sampleRate
	if did := decodeDeviceID(deviceID); did != nil {
		cfg.Capture.DeviceID = did.Pointer()
	}
	dev, err := malgo.InitDevice(m.ctx.Context, cfg, malgo.DeviceCallbacks{Data: m.onData})
	if err != nil {
		return err
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return err
	}
	m.dev = dev
	m.opened = time.Now()
	return nil
}

func (m *micCapture) onData(_, in []byte, _ uint32) {
	m.lastData.Store(time.Now().UnixNano())
	m.mu.Lock()
	m.buf = append(m.buf, in...)
	if over := len(m.buf) - m.max; over > 0 {
		n := copy(m.buf, m.buf[over:])
		m.buf = m.buf[:n]
	}
	m.mu.Unlock()
}

func (m *micCapture) Take() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.buf) == 0 {
		return nil
	}
	out := m.buf
	m.buf = make([]byte, 0, len(out))
	return out
}

func (m *micCapture) Alive() bool {
	if m.closed.Load() || m.dev == nil || !m.dev.IsStarted() {
		return false
	}
	last := m.lastData.Load()
	if last == 0 {
		return time.Since(m.opened) < micDeadAfter
	}
	return time.Since(time.Unix(0, last)) < micDeadAfter
}

func (m *micCapture) Close() {
	if m.closed.Swap(true) {
		return
	}
	if m.dev != nil {
		_ = m.dev.Stop()
		m.dev.Uninit()
	}
	m.ctx.Uninit()
	m.ctx.Free()
}

var (
	probeMu  sync.Mutex
	probeAt  time.Time
	probeErr error
)

func listenCapable(fresh bool) error {
	probeMu.Lock()
	defer probeMu.Unlock()
	if !fresh && !probeAt.IsZero() && time.Since(probeAt) < listenProbeKeep {
		return probeErr
	}
	start := time.Now()
	probeErr = winaudio.Capable()
	probeAt = time.Now()
	if probeErr != nil {
		log.Printf("listen: this Windows cannot give the sound of one program (%v), checked in %d ms", probeErr, time.Since(start).Milliseconds())
	} else {
		log.Printf("listen: this Windows can give the sound of one program, checked in %d ms", time.Since(start).Milliseconds())
	}
	return probeErr
}

func listenWant(cfg *Config) listen.Want {
	w := listen.Want{Mic: bool(cfg.SubtitlesMic)}
	if !cfg.SubtitlesSource.Apps() {
		w.Whole = true
		return w
	}
	if err := listenCapable(false); err != nil {
		log.Printf("listen: the chosen programs cannot be heard on this Windows, subtitles listen to the whole sound")
		w.Whole = true
		return w
	}
	w.Apps = append(listen.Apps(nil), cfg.SubtitlesApps...)
	return w
}

type engineSound struct {
	e   *listen.Engine
	sys *listenSys
}

func openListenSound(sys listen.System, want listen.Want) (*engineSound, error) {
	e, err := listen.NewEngine(sys, sampleRate, want, log.Printf, nil)
	if err != nil {
		return nil, err
	}
	e.Run(listenScanEvery)
	if !want.Plain() {
		log.Printf("listen: subtitles listen to %s", want)
	}
	es := &engineSound{e: e}
	if ls, ok := sys.(*listenSys); ok {
		es.sys = ls
	}
	return es, nil
}

func (s *engineSound) setMic(id string) {
	if s.sys == nil || !s.sys.setMic(id) {
		return
	}
	if s.e.Want().Mic {
		log.Printf("listen: the microphone for dictation changed, subtitles hear the new one")
		s.e.ReopenMic()
	}
}

func (s *engineSound) take() []byte          { return s.e.Take() }
func (s *engineSound) running() bool         { return s.e.Running() }
func (s *engineSound) reopen() error         { return s.e.Reopen() }
func (s *engineSound) close()                { s.e.Close() }
func (s *engineSound) openCount() int32      { return s.e.Opens() }
func (s *engineSound) status() listen.Status { return s.e.Status() }

func (s *engineSound) set(want listen.Want) error {
	if wantSame(s.e.Want(), want) {
		return nil
	}
	return s.e.Set(want)
}

func wantSame(a, b listen.Want) bool {
	if a.Whole != b.Whole || a.Mic != b.Mic || len(a.Apps) != len(b.Apps) {
		return false
	}
	for i := range a.Apps {
		if !strings.EqualFold(a.Apps[i], b.Apps[i]) {
			return false
		}
	}
	return true
}

type listenItem struct {
	File   string  `json:"file"`
	Name   string  `json:"name"`
	State  string  `json:"state"`
	Level  float32 `json:"level"`
	Chosen bool    `json:"chosen"`
	Icon16 []byte  `json:"icon16,omitempty"`
	Icon32 []byte  `json:"icon32,omitempty"`
}

var (
	listenNames = appname.NewCache(appname.ReadVersion)
	iconMu      sync.Mutex
	iconCache   = map[string][2][]byte{}
)

func listenIcons(path string) ([]byte, []byte) {
	key := strings.ToLower(path)
	iconMu.Lock()
	if v, ok := iconCache[key]; ok {
		iconMu.Unlock()
		return v[0], v[1]
	}
	iconMu.Unlock()
	a, _ := winaudio.IconPNG(path, 16)
	b, _ := winaudio.IconPNG(path, 32)
	iconMu.Lock()
	iconCache[key] = [2][]byte{a, b}
	iconMu.Unlock()
	return a, b
}

var errNoSessions = errors.New("the sound sessions cannot be read")

var (
	seenMu    sync.Mutex
	seenPaths = map[string]string{}
)

func listenSeenPaths() map[string]string {
	seenMu.Lock()
	defer seenMu.Unlock()
	out := make(map[string]string, len(seenPaths))
	for k, v := range seenPaths {
		out[k] = v
	}
	return out
}

func storedPath(paths listen.AppPaths, file string) string {
	p := paths.Path(file)
	if p == "" {
		return ""
	}
	if st, err := os.Stat(p); err != nil || st.IsDir() {
		return ""
	}
	return p
}

func listenPrograms(apps listen.Apps, paths listen.AppPaths, icons bool) ([]listenItem, error) {
	sys := &listenSys{root: winaudio.SystemRoot()}
	t, err := sys.Processes()
	if err != nil {
		return nil, err
	}
	sessions, err := winaudio.Levels()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errNoSessions, err)
	}
	progs := listen.WithRemembered(sys.Rule().Programs(t, sessions, sys.Self()), apps)
	out := make([]listenItem, 0, len(progs))
	for _, p := range progs {
		it := listenItem{File: p.File, State: p.State(), Level: p.Level, Chosen: apps.Has(p.File)}
		path := p.Path
		if path != "" && strings.ContainsAny(path, `\/`) {
			seenMu.Lock()
			seenPaths[strings.ToLower(p.File)] = path
			seenMu.Unlock()
		}
		if path == "" {
			path = storedPath(paths, p.File)
		}
		if path != "" {
			it.Name = listenNames.Name(path)
			if icons {
				it.Icon16, it.Icon32 = listenIcons(path)
			}
		} else {
			it.Name = rememberedName(p.File)
		}
		out = append(out, it)
	}
	noteKnownNames(out)
	return out, nil
}

var (
	knownMu    sync.Mutex
	knownNames = map[string]string{}
)

func rememberedName(file string) string {
	knownMu.Lock()
	defer knownMu.Unlock()
	if n, ok := knownNames[strings.ToLower(file)]; ok {
		return n
	}
	return appname.FileName(file)
}

func noteKnownNames(items []listenItem) {
	knownMu.Lock()
	defer knownMu.Unlock()
	for _, it := range items {
		if it.State != listen.StateGone && it.Name != "" {
			knownNames[strings.ToLower(it.File)] = it.Name
		}
	}
}

func listenLevels() (map[string]float32, error) {
	sys := &listenSys{root: winaudio.SystemRoot()}
	t, err := sys.Processes()
	if err != nil {
		return nil, err
	}
	sessions, err := winaudio.Levels()
	if err != nil {
		return nil, err
	}
	out := map[string]float32{}
	for _, p := range sys.Rule().Programs(t, sessions, sys.Self()) {
		out[strings.ToLower(p.File)] = p.Level
	}
	return out, nil
}

func sortedKeys(m map[string]float32) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type listenState struct {
	Source  string   `json:"source"`
	Whole   bool     `json:"whole"`
	Capable bool     `json:"capable"`
	Mic     string   `json:"mic"`
	Chosen  []string `json:"chosen"`
	Playing []string `json:"playing"`
	Waiting bool     `json:"waiting"`
	Quiet   bool     `json:"quiet"`
}

var (
	nameLooked   = map[string]time.Time{}
	nameLookedMu sync.Mutex
)

func listenDisplayName(file string, paths listen.AppPaths) string {
	key := strings.ToLower(file)
	knownMu.Lock()
	n, ok := knownNames[key]
	knownMu.Unlock()
	if ok {
		return n
	}
	nameLookedMu.Lock()
	at, tried := nameLooked[key]
	if !tried || time.Since(at) > 30*time.Second {
		nameLooked[key] = time.Now()
		tried = false
	}
	nameLookedMu.Unlock()
	if !tried {
		if t, err := winaudio.Processes(); err == nil {
			for _, p := range t {
				if strings.EqualFold(listen.FileOf(p.Path), file) && strings.ContainsAny(p.Path, `\/`) {
					name := listenNames.Name(p.Path)
					knownMu.Lock()
					knownNames[key] = name
					knownMu.Unlock()
					return name
				}
			}
		}
	}
	if p := storedPath(paths, file); p != "" {
		return listenNames.Name(p)
	}
	return appname.FileName(file)
}

func listenNamesOf(files []string, paths listen.AppPaths) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, listenDisplayName(f, paths))
	}
	return out
}

func listenStateOf(cfg *Config, st *listen.Status) listenState {
	capable := listenCapable(false) == nil
	ls := listenState{Source: string(listen.CleanSource(string(cfg.SubtitlesSource))), Capable: capable, Chosen: []string{}, Playing: []string{}}
	if st == nil {
		ls.Whole = !cfg.SubtitlesSource.Apps() || !capable
		ls.Mic = listen.MicOff
		if cfg.SubtitlesMic {
			ls.Mic = listen.MicOn
		}
		if !ls.Whole {
			ls.Chosen = listenNamesOf(cfg.SubtitlesApps, cfg.SubtitlesAppPaths)
		}
		return ls
	}
	ls.Whole, ls.Mic, ls.Waiting, ls.Quiet = st.Whole, st.Mic, st.Waiting, st.Quiet
	if !st.Whole {
		ls.Chosen = listenNamesOf(st.Chosen, cfg.SubtitlesAppPaths)
		ls.Playing = listenNamesOf(st.Listening, cfg.SubtitlesAppPaths)
	}
	return ls
}

type listenPage struct {
	Capable  bool         `json:"capable"`
	Reason   string       `json:"reason,omitempty"`
	Programs []listenItem `json:"programs"`
	Error    string       `json:"error,omitempty"`
}

func listenPageJSON(cfg *Config, fresh bool) string {
	out := listenPage{Programs: []listenItem{}}
	if err := listenCapable(fresh); err != nil {
		out.Reason = err.Error()
	} else {
		out.Capable = true
	}
	items, err := listenPrograms(cfg.SubtitlesApps, cfg.SubtitlesAppPaths, true)
	if err != nil {
		out.Error = err.Error()
	} else {
		out.Programs = items
	}
	b, _ := json.Marshal(out)
	return string(b)
}

type listenLevel struct {
	Level  float32 `json:"l"`
	Active bool    `json:"a"`
}

var (
	levelMu    sync.Mutex
	levelTable listen.Table
	levelAt    time.Time
)

func listenLevelsJSON() string {
	sys := &listenSys{root: winaudio.SystemRoot()}
	levelMu.Lock()
	if levelTable == nil || time.Since(levelAt) > 2*time.Second {
		if t, err := sys.Processes(); err == nil {
			levelTable, levelAt = t, time.Now()
		}
	}
	t := levelTable
	levelMu.Unlock()
	sessions, err := winaudio.Levels()
	if err != nil || t == nil {
		return "{}"
	}
	out := map[string]listenLevel{}
	for _, p := range sys.Rule().Programs(t, sessions, sys.Self()) {
		out[strings.ToLower(p.File)] = listenLevel{Level: p.Level, Active: p.Active}
	}
	b, _ := json.Marshal(out)
	return string(b)
}
