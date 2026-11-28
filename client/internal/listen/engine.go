package listen

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Capture interface {
	Take() []byte
	Alive() bool
	Close()
}

type Reopener interface {
	Reopen() error
}

type System interface {
	Self() uint32
	Rule() Rule
	Processes() (Table, error)
	Sessions() ([]Session, error)
	OpenProgram(pid uint32) (Capture, error)
	OpenWhole() (Capture, error)
	OpenMic() (Capture, error)
}

type Want struct {
	Whole bool
	Apps  Apps
	Mic   bool
}

func (w Want) Plain() bool { return w.Whole && !w.Mic }

func (w Want) String() string {
	src := "the whole sound"
	if !w.Whole {
		if len(w.Apps) == 0 {
			src = "no chosen program"
		} else {
			src = "the programs " + strings.Join(w.Apps, ", ")
		}
	}
	if w.Mic {
		src += " and the microphone"
	}
	return src
}

const (
	MicOff    = "off"
	MicOn     = "on"
	MicFailed = "failed"

	retryAfter = 10 * time.Second
	waitHold   = 3 * time.Second
)

type Status struct {
	Whole     bool
	Chosen    []string
	Running   []string
	Listening []string
	Waiting   bool
	Quiet     bool
	Mic       string
	MicError  string
	Captures  int
	Together  []Together
}

type progCap struct {
	file string
	id   string
	cap  Capture
}

type Engine struct {
	sys  System
	rate int
	logf func(string, ...any)
	now  func() time.Time

	mu        sync.Mutex
	want      Want
	mix       *Mixer
	mixing    bool
	whole     Capture
	mic       Capture
	micErr    string
	micTried  time.Time
	progs     map[uint32]*progCap
	failed    map[uint32]time.Time
	status    Status
	opens     int32
	closed    bool
	lastWait  int
	lastHeard string
	lastPlay  time.Time
	lastList  []string
	scanMu    sync.Mutex
	mem       []Remembered
	seen      []Program
	together  []Together
	heardWith map[string]Together
	badRead   string

	stopCh chan struct{}
	runs   sync.Once
}

func NewEngine(sys System, rate int, want Want, logf func(string, ...any), now func() time.Time) (*Engine, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if now == nil {
		now = time.Now
	}
	e := &Engine{
		sys:      sys,
		rate:     rate,
		logf:     logf,
		now:      now,
		want:     cleanWant(want),
		progs:    map[uint32]*progCap{},
		failed:   map[uint32]time.Time{},
		lastWait: -1,
		stopCh:   make(chan struct{}),
	}
	if e.want.Whole {
		c, err := sys.OpenWhole()
		if err != nil {
			return nil, err
		}
		e.whole = c
		e.opens++
	}
	if !e.want.Plain() {
		e.mixing = true
		e.mix = NewMixer(rate, now())
		if e.whole != nil {
			e.mix.Add("whole")
		}
	}
	e.Scan()
	return e, nil
}

func cleanWant(w Want) Want {
	w.Apps = CleanApps(w.Apps)
	return w
}

func (e *Engine) Run(every time.Duration) {
	e.runs.Do(func() {
		go func() {
			t := time.NewTicker(every)
			defer t.Stop()
			for {
				select {
				case <-e.stopCh:
					return
				case <-t.C:
					e.Scan()
				}
			}
		}()
	})
}

func (e *Engine) Set(w Want) error {
	w = cleanWant(w)
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return errors.New("the listening has ended")
	}
	old := e.want
	e.want = w
	needWhole := w.Whole && e.whole == nil
	var dropWhole Capture
	if !w.Whole && e.whole != nil {
		dropWhole = e.whole
		e.whole = nil
		if e.mix != nil {
			e.mix.Remove("whole")
		}
	}
	if w.Mic && !old.Mic {
		e.micTried = time.Time{}
	}
	e.mu.Unlock()
	if dropWhole != nil {
		dropWhole.Close()
	}
	if needWhole {
		c, err := e.sys.OpenWhole()
		if err != nil {
			e.mu.Lock()
			e.want = old
			e.mu.Unlock()
			return err
		}
		e.mu.Lock()
		e.whole = c
		e.opens++
		e.mu.Unlock()
	}
	e.logf("listen: now listening to %s", w)
	e.Scan()
	return nil
}

func (e *Engine) Want() Want {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.want
}

type moved struct {
	pc   *progCap
	to   uint32
	file string
}

func (e *Engine) unhear(pid uint32) *progCap {
	pc := e.progs[pid]
	delete(e.progs, pid)
	if e.mix != nil {
		e.mix.Remove(pc.id)
	}
	return pc
}

func (e *Engine) read(w Want, mem []Remembered, skip map[uint32]bool) ([]Program, Plan, bool) {
	t, err := e.sys.Processes()
	if err != nil {
		e.noteBadRead("the process list cannot be read", err)
		return nil, Plan{}, false
	}
	s, err := e.sys.Sessions()
	if err != nil {
		e.noteBadRead("the sound sessions cannot be read", err)
		return nil, Plan{}, false
	}
	e.badRead = ""
	rule := e.sys.Rule()
	self := e.sys.Self()
	return rule.Programs(t, s, self), rule.Plan(t, s, w.Apps, self, mem, skip), true
}

func (e *Engine) noteBadRead(what string, err error) {
	if e.badRead == what {
		return
	}
	e.badRead = what
	e.logf("listen: %s, the programs stay heard as they are until it can: %v", what, err)
}

func (e *Engine) Scan() {
	e.scanMu.Lock()
	defer e.scanMu.Unlock()
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	w := e.want
	now := e.now()
	mem := e.mem
	skip := map[uint32]bool{}
	for pid, at := range e.failed {
		if now.Sub(at) < retryAfter {
			skip[pid] = true
		}
	}
	e.mu.Unlock()

	read := true
	var progs []Program
	var plan Plan
	if !w.Whole {
		progs, plan, read = e.read(w, mem, skip)
	}

	e.mu.Lock()
	var drop []*progCap
	var shift []moved
	var open []uint32
	files := map[uint32]string{}
	pending := map[uint32]uint32{}
	if read {
		for _, tg := range plan.Targets {
			files[tg.PID] = tg.File
		}
		for pid, pc := range e.progs {
			if !pc.cap.Alive() {
				drop = append(drop, e.unhear(pid))
			}
		}
		for pid := range files {
			if _, have := e.progs[pid]; !have {
				open = append(open, pid)
			}
		}
		for pid := range e.progs {
			if _, keep := files[pid]; keep {
				continue
			}
			out, inside := plan.Within[pid]
			_, outHeard := e.progs[out]
			switch {
			case inside && outHeard:
				shift = append(shift, moved{pc: e.unhear(pid), to: out, file: files[out]})
			case inside:
				pending[pid] = out
			default:
				drop = append(drop, e.unhear(pid))
			}
		}
		remembered := map[uint32]bool{}
		for _, m := range plan.Remember {
			remembered[m.PID] = true
		}
		for pid := range e.failed {
			if !remembered[pid] {
				delete(e.failed, pid)
			}
		}
		e.mem = plan.Remember
		e.seen = progs
		e.together = pairs(plan.Together)
	}
	var dropMic Capture
	openMic := false
	if !w.Mic && e.mic != nil {
		dropMic = e.mic
		e.mic = nil
		e.micErr = ""
		if e.mix != nil {
			e.mix.Remove("mic")
		}
	}
	if w.Mic && e.mic != nil && !e.mic.Alive() {
		dropMic = e.mic
		e.mic = nil
		e.micErr = "the microphone stopped delivering sound"
		e.micTried = now
		if e.mix != nil {
			e.mix.Remove("mic")
		}
		e.logf("listen: the microphone stopped delivering sound, it is reopened in %d s", int(retryAfter/time.Second))
	}
	if w.Mic && e.mic == nil && (e.micTried.IsZero() || now.Sub(e.micTried) >= retryAfter) {
		openMic = true
		e.micTried = now
	}
	e.mu.Unlock()

	sort.Slice(drop, func(i, j int) bool { return drop[i].id < drop[j].id })
	for _, pc := range drop {
		pc.cap.Close()
		e.logf("listen: %s (process %s) is no longer heard", pc.file, strings.TrimPrefix(pc.id, "p"))
	}
	for _, m := range shift {
		m.pc.cap.Close()
		e.logShift(m)
	}
	if dropMic != nil {
		dropMic.Close()
	}
	sort.Slice(open, func(i, j int) bool { return open[i] < open[j] })
	opened := map[uint32]Capture{}
	for _, pid := range open {
		c, err := e.sys.OpenProgram(pid)
		if err != nil {
			e.mu.Lock()
			e.failed[pid] = now
			e.mu.Unlock()
			e.logf("listen: %s (process %d) cannot be listened to: %v", files[pid], pid, err)
			continue
		}
		opened[pid] = c
	}
	var mic Capture
	var micErr error
	if openMic {
		mic, micErr = e.sys.OpenMic()
		if micErr != nil {
			e.logf("listen: the microphone cannot be opened, subtitles go on without it: %v", micErr)
		} else {
			e.logf("listen: the microphone is heard too")
		}
	}

	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		for _, c := range opened {
			c.Close()
		}
		if mic != nil {
			mic.Close()
		}
		return
	}
	for _, pid := range open {
		c, ok := opened[pid]
		if !ok {
			continue
		}
		pc := &progCap{file: files[pid], id: fmt.Sprintf("p%d", pid), cap: c}
		e.progs[pid] = pc
		e.opens++
		if e.mix != nil {
			e.mix.Add(pc.id)
		}
		e.logf("listen: %s (process %d) is heard", pc.file, pid)
	}
	var later []moved
	for pid, out := range pending {
		_, heard := e.progs[out]
		_, still := e.progs[pid]
		if heard && still {
			later = append(later, moved{pc: e.unhear(pid), to: out, file: files[out]})
		}
	}
	if openMic {
		if micErr != nil {
			e.micErr = micErr.Error()
		} else if e.want.Mic {
			e.mic = mic
			e.micErr = ""
			e.opens++
			if e.mix != nil {
				e.mix.Add("mic")
			}
		} else {
			mic.Close()
		}
	}
	if w.Whole {
		e.heardWith = nil
	} else if read {
		e.noteTogether()
	}
	e.status = e.makeStatus(e.seen, now)
	e.mu.Unlock()
	sort.Slice(later, func(i, j int) bool { return later[i].pc.id < later[j].pc.id })
	for _, m := range later {
		m.pc.cap.Close()
		e.logShift(m)
	}
}

func (e *Engine) logShift(m moved) {
	e.logf("listen: %s is now heard through process %d of %s, which gives the sound of process %s too", m.pc.file, m.to, m.file, strings.TrimPrefix(m.pc.id, "p"))
}

func (e *Engine) noteTogether() {
	now := map[string]Together{}
	var keys []string
	for _, x := range e.together {
		k := strings.ToLower(x.File + "|" + x.With)
		now[k] = x
		keys = append(keys, k)
	}
	for _, k := range keys {
		if _, had := e.heardWith[k]; !had {
			x := now[k]
			e.logf("listen: %s is heard together with %s: it was started, directly or through other programs, by process %d of %s, and Windows gives the sound of a process together with the sound of the processes it started", x.File, x.With, x.Through, x.With)
		}
	}
	var gone []string
	for k := range e.heardWith {
		if _, still := now[k]; !still {
			gone = append(gone, k)
		}
	}
	sort.Strings(gone)
	for _, k := range gone {
		x := e.heardWith[k]
		e.logf("listen: %s is no longer heard together with %s", x.File, x.With)
	}
	e.heardWith = now
}

func (e *Engine) makeStatus(progs []Program, now time.Time) Status {
	w := e.want
	st := Status{Whole: w.Whole, Chosen: append([]string(nil), w.Apps...), Captures: len(e.progs), Together: append([]Together(nil), e.together...)}
	switch {
	case !w.Mic:
		st.Mic = MicOff
	case e.mic != nil:
		st.Mic = MicOn
	default:
		st.Mic = MicFailed
		st.MicError = e.micErr
	}
	if w.Whole {
		e.noteWaiting(0, nil)
		return st
	}
	for _, app := range w.Apps {
		for _, p := range progs {
			if !strings.EqualFold(p.File, app) {
				continue
			}
			st.Running = append(st.Running, p.File)
			if p.Active {
				st.Listening = append(st.Listening, p.File)
			}
		}
		if !contains(st.Running, app) {
			for _, pc := range e.progs {
				if strings.EqualFold(pc.file, app) {
					st.Running = append(st.Running, pc.file)
					break
				}
			}
		}
	}
	if len(st.Listening) > 0 {
		e.lastPlay, e.lastList = now, st.Listening
	} else if !e.lastPlay.IsZero() && now.Sub(e.lastPlay) < waitHold && len(e.progs) > 0 {
		st.Listening = append([]string(nil), e.lastList...)
	}
	st.Quiet = len(st.Listening) == 0
	st.Waiting = st.Quiet && st.Mic != MicOn
	wait := 0
	if st.Waiting {
		wait = 1
	} else if st.Quiet {
		wait = 2
	}
	e.noteWaiting(wait, st.Listening)
	return st
}

func (e *Engine) noteWaiting(wait int, heard []string) {
	h := strings.Join(heard, ", ")
	if wait == e.lastWait && h == e.lastHeard {
		return
	}
	first := e.lastWait < 0
	e.lastWait, e.lastHeard = wait, h
	switch {
	case e.want.Whole:
		return
	case wait == 1 && len(e.want.Apps) == 0:
		e.logf("listen: waiting, no program is chosen")
	case wait == 1:
		e.logf("listen: waiting, none of the chosen programs plays (%s)", strings.Join(e.want.Apps, ", "))
	case wait == 2:
		e.logf("listen: none of the chosen programs plays, the microphone is heard")
	case first || h != "":
		e.logf("listen: playing now: %s", h)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.status
	st.Chosen = append([]string(nil), st.Chosen...)
	st.Running = append([]string(nil), st.Running...)
	st.Listening = append([]string(nil), st.Listening...)
	st.Together = append([]Together(nil), st.Together...)
	return st
}

func (e *Engine) Take() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	if e.want.Plain() && len(e.progs) == 0 && e.mic == nil && e.whole != nil {
		e.mixing = false
		e.mix = nil
		return e.whole.Take()
	}
	now := e.now()
	if !e.mixing {
		e.mixing = true
		e.mix = NewMixer(e.rate, now)
		if e.whole != nil {
			e.mix.Add("whole")
		}
		if e.mic != nil {
			e.mix.Add("mic")
		}
		for _, pc := range e.progs {
			e.mix.Add(pc.id)
		}
	}
	if e.whole != nil {
		e.mix.Push("whole", e.whole.Take())
	}
	if e.mic != nil {
		e.mix.Push("mic", e.mic.Take())
	}
	for _, pc := range e.progs {
		e.mix.Push(pc.id, pc.cap.Take())
	}
	return e.mix.Mix(now)
}

func (e *Engine) Running() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false
	}
	if e.want.Whole {
		return e.whole != nil && e.whole.Alive()
	}
	return true
}

func (e *Engine) Reopen() error {
	e.mu.Lock()
	w := e.whole
	e.mu.Unlock()
	if w == nil {
		return nil
	}
	if r, ok := w.(Reopener); ok {
		err := r.Reopen()
		if err == nil {
			e.mu.Lock()
			e.opens++
			e.mu.Unlock()
		}
		return err
	}
	return nil
}

func (e *Engine) Opens() int32 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.opens
}

func (e *Engine) Stats() []MixStats {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mix == nil {
		return nil
	}
	return e.mix.Stats()
}

func (e *Engine) Clipped() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mix == nil {
		return 0
	}
	return e.mix.Clipped()
}

func (e *Engine) ReopenMic() {
	e.mu.Lock()
	m := e.mic
	e.mic = nil
	e.micErr = ""
	e.micTried = time.Time{}
	if m != nil && e.mix != nil {
		e.mix.Remove("mic")
	}
	e.mu.Unlock()
	if m != nil {
		m.Close()
	}
	e.Scan()
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	close(e.stopCh)
	caps := []Capture{}
	if e.whole != nil {
		caps = append(caps, e.whole)
	}
	if e.mic != nil {
		caps = append(caps, e.mic)
	}
	for _, pc := range e.progs {
		caps = append(caps, pc.cap)
	}
	e.whole, e.mic, e.progs = nil, nil, map[uint32]*progCap{}
	e.mu.Unlock()
	for _, c := range caps {
		c.Close()
	}
}
