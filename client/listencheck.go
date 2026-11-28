package main

import (
	"bytes"
	"fmt"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"holdtotype/internal/listen"
	"holdtotype/internal/subtitles"
	"holdtotype/internal/winaudio"
)

func pngSize(b []byte) string {
	if len(b) == 0 {
		return "none"
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return fmt.Sprintf("%d bytes, unreadable", len(b))
	}
	return fmt.Sprintf("%dx%d, %d bytes", c.Width, c.Height, len(b))
}

func runListenCheck(args []string) {
	if len(args) > 0 && args[0] == "capture" {
		runListenCapture(args[1:])
		return
	}
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Printf("config: %v", err)
		return
	}
	start := time.Now()
	err = listenCapable(true)
	log.Printf("listencheck: capability: %v (%d ms)", err == nil, time.Since(start).Milliseconds())
	start = time.Now()
	t, perr := winaudio.Processes()
	log.Printf("listencheck: %d processes read in %d ms (%v)", len(t), time.Since(start).Milliseconds(), perr)
	start = time.Now()
	sessions, serr := winaudio.Sessions()
	log.Printf("listencheck: %d sound sessions read in %d ms (%v)", len(sessions), time.Since(start).Milliseconds(), serr)
	log.Printf("listencheck: settings: source %s, programs %q, their paths %q, microphone %v", cfg.SubtitlesSource, []string(cfg.SubtitlesApps), map[string]string(cfg.SubtitlesAppPaths), bool(cfg.SubtitlesMic))
	start = time.Now()
	items, lerr := listenPrograms(cfg.SubtitlesApps, cfg.SubtitlesAppPaths, true)
	if lerr != nil {
		log.Printf("listencheck: the list cannot be made: %v", lerr)
		return
	}
	log.Printf("listencheck: the list of %d programs with icons made in %d ms", len(items), time.Since(start).Milliseconds())
	for _, it := range items {
		log.Printf("listencheck: %s | name %q | state %s | chosen %v | level %.3f | icon 16: %s | icon 32: %s",
			it.File, it.Name, it.State, it.Chosen, it.Level, pngSize(it.Icon16), pngSize(it.Icon32))
	}
	if perr == nil && serr == nil {
		for _, it := range items {
			logListenPlan(t, sessions, it.File+" alone", listen.Apps{it.File})
		}
		if cfg.SubtitlesSource.Apps() && len(cfg.SubtitlesApps) > 0 {
			logListenPlan(t, sessions, "the chosen programs", cfg.SubtitlesApps)
		}
	}
	start = time.Now()
	if _, err := listenPrograms(cfg.SubtitlesApps, cfg.SubtitlesAppPaths, true); err == nil {
		log.Printf("listencheck: the list again, icons from the cache, in %d ms", time.Since(start).Milliseconds())
	}
	var times []string
	for i := 0; i < 5; i++ {
		s := time.Now()
		lv, err := listenLevels()
		if err != nil {
			log.Printf("listencheck: levels: %v", err)
			break
		}
		times = append(times, fmt.Sprintf("%d ms", time.Since(s).Milliseconds()))
		var parts []string
		for _, k := range sortedKeys(lv) {
			parts = append(parts, fmt.Sprintf("%s %.3f", k, lv[k]))
		}
		log.Printf("listencheck: levels: %s", strings.Join(parts, ", "))
		time.Sleep(200 * time.Millisecond)
	}
	log.Printf("listencheck: reading the levels took %s", strings.Join(times, ", "))
	start = time.Now()
	page := listenPageJSON(cfg, false)
	log.Printf("listencheck: the list for the settings page: %d bytes in %d ms", len(page), time.Since(start).Milliseconds())
	start = time.Now()
	lv := listenLevelsJSON()
	log.Printf("listencheck: the levels for the settings page: %s in %d ms", lv, time.Since(start).Milliseconds())
	st := listenStateOf(cfg, nil)
	log.Printf("listencheck: the subtitles card without a run: whole %v, capable %v, microphone %s, chosen %q", st.Whole, st.Capable, st.Mic, st.Chosen)
	log.Printf("listencheck: done")
}

func logListenPlan(t listen.Table, sessions []listen.Session, what string, apps listen.Apps) {
	rule := listen.Rule{System: winaudio.SystemRoot()}
	self := winaudio.Self()
	plan := rule.Plan(t, sessions, apps, self, nil, nil)
	own := 0
	for pid := range t {
		if root, ok := t[rule.Root(t, pid)]; ok && pid != self && apps.Has(listen.FileOf(root.Path)) {
			own++
		}
	}
	var through []string
	for _, tg := range plan.Targets {
		through = append(through, fmt.Sprintf("process %d (%s, program root %d)", tg.PID, listen.FileOf(t[tg.PID].Path), rule.Root(t, tg.PID)))
	}
	if len(through) == 0 {
		log.Printf("listencheck: %s: no process to listen through now, %d processes of the program", what, own)
	} else {
		log.Printf("listencheck: %s: heard through %s, of %d processes of the program, %d with a sound session inside a captured tree", what, strings.Join(through, ", "), own, len(plan.Within))
	}
	for _, x := range plan.Together {
		log.Printf("listencheck: %s: %s (process %d) would be heard together with %s, being inside the tree of process %d", what, x.File, x.PID, x.With, x.Through)
	}
}

type checkSys struct {
	*listenSys
	mu   sync.Mutex
	caps []*winaudio.ProcCapture
	pids []uint32
}

func (s *checkSys) OpenProgram(pid uint32) (listen.Capture, error) {
	c, err := winaudio.OpenProcess(pid, sampleRate)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.caps = append(s.caps, c)
	s.pids = append(s.pids, pid)
	s.mu.Unlock()
	return c, nil
}

func (s *checkSys) OpenMic() (listen.Capture, error) {
	return nil, fmt.Errorf("the microphone is never opened in a check")
}

func runListenCapture(args []string) {
	if len(args) < 1 {
		log.Printf("listencheck: capture needs a program file name")
		return
	}
	file := args[0]
	seconds := 10
	if len(args) > 1 {
		if n, err := strconv.Atoi(args[1]); err == nil && n > 0 {
			seconds = n
		}
	}
	sys := &checkSys{listenSys: &listenSys{root: winaudio.SystemRoot()}}
	want := listen.Want{Apps: listen.CleanApps(strings.Split(file, ","))}
	if file == "all" {
		want = listen.Want{Whole: true}
	}
	e, err := listen.NewEngine(sys, sampleRate, want, log.Printf, nil)
	if err != nil {
		log.Printf("listencheck: %v", err)
		return
	}
	e.Run(listenScanEvery)
	defer e.Close()
	log.Printf("listencheck: capturing %s for %d s, numbers only: nothing is saved or recognised", file, seconds)
	total := listen.NewTally(sampleRate)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	sec := listen.NewTally(sampleRate)
	n := 0
	for range tick.C {
		data := e.Take()
		total.Add(data)
		sec.Add(data)
		n++
		if n%10 == 0 {
			st := e.Status()
			log.Printf("listencheck: second %d: %d bytes, peak %.1f dBFS, sound in %.0f%% of 20 ms frames, captures %d, waiting %v, playing %q",
				n/10, sec.Bytes, sec.PeakDBFS(), 100*sec.LoudShare(), st.Captures, st.Waiting, st.Listening)
			sec = listen.NewTally(sampleRate)
		}
		if n >= seconds*10 {
			break
		}
	}
	log.Printf("listencheck: total: %.1f s of sound in %d bytes, peak %.1f dBFS, sound in %.1f%% of %d frames",
		total.Seconds(), total.Bytes, total.PeakDBFS(), 100*total.LoudShare(), total.Frames)
	for _, m := range e.Stats() {
		log.Printf("listencheck: source %s: %d samples in, %d out, %d waiting, %d underruns, %d samples dropped to keep pace, peak %d",
			m.ID, m.Pushed, m.Taken, m.Backlog, m.Under, m.Trimmed, m.Peak)
	}
	sys.mu.Lock()
	for i, c := range sys.caps {
		s := c.Stats()
		log.Printf("listencheck: capture of process %d: %d packets, %d of them marked silent, %d frames, %d bytes dropped", sys.pids[i], s.Packets, s.Silent, s.Frames, s.Dropped)
	}
	sys.mu.Unlock()
	log.Printf("listencheck: done")
}

func runListenPlay(args []string) {
	if len(args) < 1 {
		log.Printf("listenplay: a WAV file is needed")
		return
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		log.Printf("listenplay: %v", err)
		return
	}
	pcm, err := subtitles.ParseWav(data, sampleRate)
	if err != nil {
		log.Printf("listenplay: %v", err)
		return
	}
	mute := false
	for _, a := range args[1:] {
		if a == "mute" {
			mute = true
		}
		if v, ok := strings.CutPrefix(a, "for="); ok {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n*sampleRate*2 < len(pcm) {
				pcm = pcm[:n*sampleRate*2]
			}
		}
	}
	res, err := winaudio.PlayHidden(pcm, sampleRate, mute, func(h winaudio.HiddenPlay) {
		log.Printf("listenplay: process %d plays %.1f s into a session of its own: volume %.2f, muted %v, buffer %d ms",
			winaudio.Self(), h.Seconds, h.VolumeSet, h.MuteSet, h.BufferMs)
	})
	if err != nil {
		log.Printf("listenplay: %v", err)
		return
	}
	log.Printf("listenplay: done, %d frames written", res.Frames)
}

type wavCapture struct{ w *wavSound }

func (c *wavCapture) Take() []byte { return c.w.take() }
func (c *wavCapture) Alive() bool  { return true }
func (c *wavCapture) Close()       {}

type wavSys struct {
	mic, app string
	at       time.Time
}

const wavProgram = "checkprogram.exe"

func (s *wavSys) Self() uint32      { return 1 }
func (s *wavSys) Rule() listen.Rule { return listen.Rule{} }

func (s *wavSys) Processes() (listen.Table, error) {
	if s.app == "" {
		return listen.Table{}, nil
	}
	return listen.Table{100: {PID: 100, Path: `C:\check\` + wavProgram, Start: 1}}, nil
}

func (s *wavSys) Sessions() ([]listen.Session, error) {
	if s.app == "" {
		return nil, nil
	}
	return []listen.Session{{PID: 100, Active: true}}, nil
}

func (s *wavSys) OpenProgram(uint32) (listen.Capture, error) { return s.open(s.app) }
func (s *wavSys) OpenMic() (listen.Capture, error)           { return s.open(s.mic) }

func (s *wavSys) OpenWhole() (listen.Capture, error) {
	return nil, fmt.Errorf("a check from files never listens to the whole sound")
}

func (s *wavSys) open(path string) (listen.Capture, error) {
	if path == "" {
		return nil, fmt.Errorf("no file")
	}
	w, err := openWavSound(path)
	if err != nil {
		return nil, err
	}
	log.Printf("subcheck: %s gives %.1f s of sound", path, w.seconds())
	return &wavCapture{w: w}, nil
}

func logListenStats(s subSound) {
	es, ok := s.(*engineSound)
	if !ok {
		return
	}
	st := es.status()
	log.Printf("subcheck: listening: whole %v, chosen %q, running %q, playing %q, waiting %v, microphone %s %s",
		st.Whole, st.Chosen, st.Running, st.Listening, st.Waiting, st.Mic, st.MicError)
	for _, m := range es.e.Stats() {
		log.Printf("subcheck: source %s: %d samples in, %d out, %d waiting, %d underruns, %d samples dropped to keep pace, peak %d",
			m.ID, m.Pushed, m.Taken, m.Backlog, m.Under, m.Trimmed, m.Peak)
	}
	log.Printf("subcheck: %d mixed samples went through the soft limiter", es.e.Clipped())
}
