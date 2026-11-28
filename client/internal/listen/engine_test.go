package listen

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeCap struct {
	mu     sync.Mutex
	v      int16
	per    int
	dead   bool
	closed bool
	reopen int
}

func (c *fakeCap) Take() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	return level(c.per, c.v)
}

func (c *fakeCap) Alive() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.dead && !c.closed
}

func (c *fakeCap) Close() {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
}

func (c *fakeCap) Reopen() error {
	c.mu.Lock()
	c.reopen++
	c.dead = false
	c.mu.Unlock()
	return nil
}

type fakeSys struct {
	mu       sync.Mutex
	table    Table
	sessions []Session
	caps     map[uint32]*fakeCap
	whole    *fakeCap
	mic      *fakeCap
	micErr   error
	progErr  map[uint32]error
	procErr  error
	sessErr  error
	opened   []uint32
	micOpens int
}

func newFakeSys() *fakeSys {
	return &fakeSys{
		table: table(
			Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 1},
			Proc{PID: 10, Parent: 4000, Path: pf + `Zoom\Zoom.exe`, Start: 5},
			Proc{PID: 11, Parent: 10, Path: pf + `Zoom\CptHost.exe`, Start: 6},
			Proc{PID: 20, Parent: 4000, Path: pf + `Chrome\chrome.exe`, Start: 5},
			Proc{PID: 21, Parent: 20, Path: pf + `Chrome\chrome.exe`, Start: 6},
			Proc{PID: 99, Parent: 4000, Path: `C:\HT\holdtotype.exe`, Start: 5},
		),
		sessions: []Session{{PID: 11, Active: true, Peak: 0.3}, {PID: 21, Active: true, Peak: 0.5}},
		caps:     map[uint32]*fakeCap{},
		progErr:  map[uint32]error{},
	}
}

func (s *fakeSys) Self() uint32 { return 99 }
func (s *fakeSys) Rule() Rule   { return Rule{System: win} }

func (s *fakeSys) Processes() (Table, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.procErr != nil {
		return nil, s.procErr
	}
	t := Table{}
	for k, v := range s.table {
		t[k] = v
	}
	return t, nil
}

func (s *fakeSys) Sessions() ([]Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sessErr != nil {
		return nil, s.sessErr
	}
	return append([]Session(nil), s.sessions...), nil
}

func (s *fakeSys) OpenProgram(pid uint32) (Capture, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.progErr[pid]; err != nil {
		return nil, err
	}
	c := &fakeCap{v: int16(pid), per: 1600}
	s.caps[pid] = c
	s.opened = append(s.opened, pid)
	return c, nil
}

func (s *fakeSys) OpenWhole() (Capture, error) {
	s.whole = &fakeCap{v: 7, per: 1600}
	return s.whole, nil
}

func (s *fakeSys) OpenMic() (Capture, error) {
	s.micOpens++
	if s.micErr != nil {
		return nil, s.micErr
	}
	s.mic = &fakeCap{v: 1000, per: 1600}
	return s.mic, nil
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newClock() *clock { return &clock{t: time.Unix(5000, 0)} }

type logs struct {
	mu    sync.Mutex
	lines []string
}

func (l *logs) f(format string, a ...any) {
	l.mu.Lock()
	l.lines = append(l.lines, fmt.Sprintf(format, a...))
	l.mu.Unlock()
}

func (l *logs) count(part string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, x := range l.lines {
		if strings.Contains(x, part) {
			n++
		}
	}
	return n
}

func (l *logs) has(part string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, x := range l.lines {
		if strings.Contains(x, part) {
			return true
		}
	}
	return false
}

func run(e *Engine, c *clock, ticks int) []int16 {
	var out []int16
	for i := 0; i < ticks; i++ {
		c.t = c.t.Add(100 * time.Millisecond)
		out = append(out, samples(e.Take())...)
	}
	return out
}

func TestEngineHearsTheChosenProgramsTogether(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"zoom.exe", "chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if !reflect.DeepEqual(sys.opened, []uint32{11, 21}) {
		t.Fatalf("opened %v, want the processes that own the sessions of both programs", sys.opened)
	}
	out := run(e, c, 5)
	if last := out[len(out)-1]; last != 32 {
		t.Fatalf("the mix is %d, want 11 + 21", last)
	}
	st := e.Status()
	if st.Waiting || !reflect.DeepEqual(st.Listening, []string{"Zoom.exe", "chrome.exe"}) || st.Mic != MicOff || st.Captures != 2 {
		t.Fatalf("status %+v", st)
	}
	if !e.Running() {
		t.Fatal("listening to programs is running")
	}
}

func TestEngineWaitsAndPicksUpPrograms(t *testing.T) {
	sys := newFakeSys()
	sys.sessions = nil
	delete(sys.table, 10)
	delete(sys.table, 11)
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"zoom.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if st := e.Status(); !st.Waiting || len(st.Running) != 0 {
		t.Fatalf("status %+v, want waiting", st)
	}
	if !lg.has("waiting, none of the chosen programs plays") {
		t.Fatalf("no waiting line in %q", lg.lines)
	}
	out := run(e, c, 3)
	for _, v := range out {
		if v != 0 {
			t.Fatal("waiting must be silence")
		}
	}
	if len(out) != 3*rate/10 {
		t.Fatalf("%d samples while waiting, the pace must go on", len(out))
	}
	sys.mu.Lock()
	sys.table[10] = Proc{PID: 10, Parent: 4000, Path: pf + `Zoom\Zoom.exe`, Start: 50}
	sys.table[11] = Proc{PID: 11, Parent: 10, Path: pf + `Zoom\CptHost.exe`, Start: 51}
	sys.sessions = []Session{{PID: 11}}
	sys.mu.Unlock()
	e.Scan()
	if st := e.Status(); !st.Waiting || !reflect.DeepEqual(st.Running, []string{"Zoom.exe"}) || st.Captures != 1 {
		t.Fatalf("status %+v, want the started program captured and still waiting while it is silent", st)
	}
	sys.mu.Lock()
	sys.sessions = []Session{{PID: 11, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	if st := e.Status(); st.Waiting || !reflect.DeepEqual(st.Listening, []string{"Zoom.exe"}) {
		t.Fatalf("status %+v, want listening", st)
	}
	if out := run(e, c, 3); out[len(out)-1] != 11 {
		t.Fatal("the started program is heard without a restart")
	}
	sys.mu.Lock()
	delete(sys.table, 10)
	delete(sys.table, 11)
	sys.sessions = nil
	sys.mu.Unlock()
	e.Scan()
	if !sys.caps[11].closed {
		t.Fatal("the capture of a program that ended must be closed")
	}
	if st := e.Status(); !st.Waiting || st.Captures != 0 {
		t.Fatalf("status %+v", st)
	}
	if !lg.has("Zoom.exe (process 11) is no longer heard") {
		t.Fatalf("logs %q", lg.lines)
	}
}

func TestEngineShortPauseIsNotWaiting(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	sys.mu.Lock()
	sys.sessions = []Session{{PID: 21}}
	sys.mu.Unlock()
	c.t = c.t.Add(time.Second)
	e.Scan()
	if st := e.Status(); st.Waiting || !reflect.DeepEqual(st.Listening, []string{"chrome.exe"}) {
		t.Fatalf("a second of a quiet session is a pause, not waiting: %+v", st)
	}
	c.t = c.t.Add(waitHold)
	e.Scan()
	if st := e.Status(); !st.Waiting {
		t.Fatalf("a longer quiet session is waiting: %+v", st)
	}
	if lg.has("waiting, none") != true {
		t.Fatal("the wait is logged once it is real")
	}
}

func TestEngineChangesChoiceInPlace(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"zoom.exe"}}, nil, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	run(e, c, 3)
	if err := e.Set(Want{Apps: Apps{"chrome.exe"}}); err != nil {
		t.Fatal(err)
	}
	if !sys.caps[11].closed || sys.caps[21] == nil {
		t.Fatal("switching programs must close one capture and open the other")
	}
	if out := run(e, c, 3); out[len(out)-1] != 21 {
		t.Fatalf("after the switch the mix is %d", out[len(out)-1])
	}
	if err := e.Set(Want{Whole: true}); err != nil {
		t.Fatal(err)
	}
	if !sys.caps[21].closed || sys.whole == nil {
		t.Fatal("switching to the whole sound closes the programs and opens the whole sound")
	}
	if got := e.Take(); len(got) != 3200 || samples(got)[0] != 7 {
		t.Fatal("the whole sound alone passes through unchanged")
	}
	if e.Status().Waiting {
		t.Fatal("the whole sound never waits")
	}
	sys.whole.dead = true
	if e.Running() {
		t.Fatal("a dead whole-sound capture is not running")
	}
	if err := e.Reopen(); err != nil || sys.whole.reopen != 1 || !e.Running() {
		t.Fatal("reopen goes to the whole-sound capture")
	}
	if err := e.Set(Want{Whole: true, Mic: true}); err != nil {
		t.Fatal(err)
	}
	out := run(e, c, 3)
	if out[len(out)-1] != 1007 {
		t.Fatalf("whole sound and microphone mix to %d, want 1007", out[len(out)-1])
	}
	if st := e.Status(); st.Mic != MicOn {
		t.Fatalf("mic %s", st.Mic)
	}
	if err := e.Set(Want{Whole: true}); err != nil {
		t.Fatal(err)
	}
	if !sys.mic.closed {
		t.Fatal("switching the microphone off closes it")
	}
}

func TestEngineMicrophoneFailureDoesNotStopTheRest(t *testing.T) {
	sys := newFakeSys()
	sys.micErr = errors.New("the device is busy")
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}, Mic: true}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	st := e.Status()
	if st.Mic != MicFailed || st.MicError != "the device is busy" || st.Captures != 1 {
		t.Fatalf("status %+v", st)
	}
	if !lg.has("the microphone cannot be opened, subtitles go on without it: the device is busy") {
		t.Fatalf("logs %q", lg.lines)
	}
	if out := run(e, c, 3); out[len(out)-1] != 21 {
		t.Fatal("the program is heard without the microphone")
	}
	e.Scan()
	if sys.micOpens != 1 {
		t.Fatal("the microphone must not be retried every second")
	}
	sys.micErr = nil
	c.t = c.t.Add(retryAfter)
	e.Scan()
	if sys.micOpens != 2 || e.Status().Mic != MicOn {
		t.Fatal("the microphone is retried after a while")
	}
	if out := run(e, c, 3); out[len(out)-1] != 1021 {
		t.Fatalf("program and microphone mix to %d", out[len(out)-1])
	}
}

func TestEngineDoesNotWaitWhileTheMicrophoneIsHeard(t *testing.T) {
	sys := newFakeSys()
	sys.sessions = nil
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}, Mic: true}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if st := e.Status(); st.Waiting || !st.Quiet || st.Mic != MicOn {
		t.Fatalf("with the microphone heard subtitles do not wait, the programs are only quiet: %+v", st)
	}
	if !lg.has("none of the chosen programs plays, the microphone is heard") || lg.has("waiting") {
		t.Fatalf("logs %q", lg.lines)
	}
	sys.micErr = errors.New("busy")
	sys.mic.dead = true
	c.t = c.t.Add(time.Second)
	e.Scan()
	if st := e.Status(); !st.Waiting || st.Mic != MicFailed {
		t.Fatalf("a microphone that is not heard leaves them waiting: %+v", st)
	}
}

func TestEngineReopensTheMicrophone(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}, Mic: true}, nil, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	first := sys.mic
	e.ReopenMic()
	if !first.closed || sys.mic == first || sys.micOpens != 2 || e.Status().Mic != MicOn {
		t.Fatal("reopening closes the old microphone and opens the new one at once")
	}
	if sys.caps[21].closed {
		t.Fatal("the programs are not touched")
	}
}

func TestEngineRetriesAProgramThatFailedLater(t *testing.T) {
	sys := newFakeSys()
	sys.progErr[21] = errors.New("access denied")
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.Status().Captures != 0 || !lg.has("chrome.exe (process 21) cannot be listened to: access denied") {
		t.Fatalf("logs %q", lg.lines)
	}
	delete(sys.progErr, 21)
	e.Scan()
	if e.Status().Captures != 0 {
		t.Fatal("a failed program is not retried at once")
	}
	c.t = c.t.Add(retryAfter)
	e.Scan()
	if e.Status().Captures != 1 {
		t.Fatal("a failed program is retried after a while")
	}
}

func TestEngineDropsADeadCapture(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, nil, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	old := sys.caps[21]
	old.dead = true
	e.Scan()
	if !old.closed {
		t.Fatal("a dead capture is closed")
	}
	if len(sys.opened) != 2 || sys.caps[21] == old || e.Status().Captures != 1 {
		t.Fatalf("opened %v, the program is opened again", sys.opened)
	}
}

func TestEngineNothingChosen(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if st := e.Status(); !st.Waiting || st.Captures != 0 {
		t.Fatalf("status %+v", st)
	}
	if !lg.has("waiting, no program is chosen") {
		t.Fatalf("logs %q", lg.lines)
	}
}

func TestEngineCloseClosesEverything(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"zoom.exe", "chrome.exe"}, Mic: true}, nil, c.now)
	if err != nil {
		t.Fatal(err)
	}
	e.Run(time.Hour)
	e.Close()
	e.Close()
	if !sys.caps[11].closed || !sys.caps[21].closed || !sys.mic.closed {
		t.Fatal("close must close every capture")
	}
	if e.Take() != nil || e.Running() {
		t.Fatal("a closed engine gives nothing")
	}
	if err := e.Set(Want{Whole: true}); err == nil {
		t.Fatal("a closed engine cannot be changed")
	}
}

func TestEngineNoSecondCaptureInsideACapturedTree(t *testing.T) {
	sys := newFakeSys()
	sys.sessions = []Session{{PID: 20, Active: true}}
	c := newClock()
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, nil, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	sys.mu.Lock()
	sys.sessions = []Session{{PID: 20, Active: true}, {PID: 21, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	if !reflect.DeepEqual(sys.opened, []uint32{20}) || e.Status().Captures != 1 {
		t.Fatalf("opened %v, the child is inside the captured tree", sys.opened)
	}
	if out := run(e, c, 3); out[len(out)-1] != 20 {
		t.Fatal("the sound goes into the mix once")
	}
}

func TestEngineOuterTargetTakesThePlaceOfAnInnerOne(t *testing.T) {
	sys := newFakeSys()
	sys.sessions = []Session{{PID: 21, Active: true}}
	sys.progErr[20] = errors.New("access denied")
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	sys.mu.Lock()
	sys.sessions = []Session{{PID: 20, Active: true}, {PID: 21, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	e.Scan()
	if sys.caps[21].closed || e.Status().Captures != 1 {
		t.Fatal("while the outer process cannot be opened the inner one stays heard")
	}
	sys.mu.Lock()
	delete(sys.progErr, 20)
	sys.mu.Unlock()
	c.t = c.t.Add(retryAfter)
	e.Scan()
	if !sys.caps[21].closed || sys.caps[20] == nil || sys.caps[20].closed || e.Status().Captures != 1 {
		t.Fatal("the outer process is opened and the inner one dropped in the same scan")
	}
	if !lg.has("chrome.exe is now heard through process 20 of chrome.exe, which gives the sound of process 21 too") || lg.has("chrome.exe (process 21) is no longer heard") {
		t.Fatalf("logs %q", lg.lines)
	}
	if out := run(e, c, 3); out[len(out)-1] != 20 {
		t.Fatalf("the mix is %d, want the outer capture alone", out[len(out)-1])
	}
}

func TestEngineFailedReadKeepsWhatIsHeard(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"zoom.exe", "chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	sys.mu.Lock()
	sys.procErr = errors.New("no snapshot")
	sys.mu.Unlock()
	e.Scan()
	e.Scan()
	st := e.Status()
	if sys.caps[11].closed || sys.caps[21].closed || st.Captures != 2 || st.Waiting || !reflect.DeepEqual(st.Listening, []string{"Zoom.exe", "chrome.exe"}) {
		t.Fatalf("status %+v, a failed process list changes nothing", st)
	}
	if out := run(e, c, 3); out[len(out)-1] != 32 {
		t.Fatalf("the mix is %d, both programs are still heard", out[len(out)-1])
	}
	if n := lg.count("the process list cannot be read"); n != 1 {
		t.Fatalf("the failure is logged %d times, want once", n)
	}
	sys.mu.Lock()
	sys.procErr = nil
	delete(sys.table, 20)
	delete(sys.table, 21)
	sys.sessions = []Session{{PID: 11, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	if !sys.caps[21].closed || e.Status().Captures != 1 {
		t.Fatal("once the list is read again a program that ended is dropped")
	}
	sys.mu.Lock()
	sys.sessErr = errors.New("no sessions")
	sys.mu.Unlock()
	e.Scan()
	if sys.caps[11].closed || e.Status().Captures != 1 || e.Status().Waiting {
		t.Fatal("failed sessions change nothing either")
	}
}

func TestEngineKeepsATargetWhoseSessionEnded(t *testing.T) {
	sys := newFakeSys()
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	sys.mu.Lock()
	sys.sessions = nil
	sys.mu.Unlock()
	e.Scan()
	if sys.caps[21].closed || e.Status().Captures != 1 {
		t.Fatal("a target stays heard while its process lives")
	}
	sys.mu.Lock()
	sys.sessions = []Session{{PID: 21, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	if !reflect.DeepEqual(sys.opened, []uint32{21}) {
		t.Fatalf("opened %v, sound after a pause comes through the same capture", sys.opened)
	}
	sys.mu.Lock()
	delete(sys.table, 21)
	sys.sessions = nil
	sys.mu.Unlock()
	e.Scan()
	if !sys.caps[21].closed || e.Status().Captures != 0 || !lg.has("chrome.exe (process 21) is no longer heard") {
		t.Fatal("a target is forgotten when its process is gone")
	}
}

func TestEngineNamesTheProgramsHeardTogether(t *testing.T) {
	sys := newFakeSys()
	sys.table[30] = Proc{PID: 30, Parent: 21, Path: pf + `Other\other.exe`, Start: 7}
	sys.sessions = []Session{{PID: 21, Active: true}, {PID: 30, Active: true}}
	c := newClock()
	var lg logs
	e, err := NewEngine(sys, rate, Want{Apps: Apps{"chrome.exe"}}, lg.f, c.now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	want := []Together{{File: "other.exe", PID: 30, With: "chrome.exe", Through: 21}}
	if st := e.Status(); !reflect.DeepEqual(st.Together, want) || st.Captures != 1 {
		t.Fatalf("status %+v", st)
	}
	e.Scan()
	if n := lg.count("other.exe is heard together with chrome.exe: it was started, directly or through other programs, by process 21 of chrome.exe"); n != 1 {
		t.Fatalf("the pair is logged %d times, want once: %q", n, lg.lines)
	}
	sys.mu.Lock()
	delete(sys.table, 30)
	sys.sessions = []Session{{PID: 21, Active: true}}
	sys.mu.Unlock()
	e.Scan()
	if st := e.Status(); len(st.Together) != 0 || !lg.has("other.exe is no longer heard together with chrome.exe") {
		t.Fatalf("status %+v, logs %q", st, lg.lines)
	}
}

func TestWantText(t *testing.T) {
	cases := map[string]Want{
		"the whole sound":                      {Whole: true},
		"the whole sound and the microphone":   {Whole: true, Mic: true},
		"the programs a.exe, b.exe":            {Apps: Apps{"a.exe", "b.exe"}},
		"no chosen program and the microphone": {Mic: true},
	}
	for want, w := range cases {
		if got := w.String(); got != want {
			t.Fatalf("%+v says %q, want %q", w, got, want)
		}
	}
}
