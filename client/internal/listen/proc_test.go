package listen

import (
	"reflect"
	"testing"
)

const (
	pf  = `C:\Program Files\`
	pfx = `C:\Program Files (x86)\`
	win = `C:\Windows\`
)

func table(ps ...Proc) Table {
	t := Table{}
	for _, p := range ps {
		t[p.PID] = p
	}
	return t
}

var rule = Rule{System: win}

func TestRootOfABrowser(t *testing.T) {
	chrome := pf + `Google\Chrome\Application\chrome.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 5000, Parent: 4000, Path: chrome, Start: 100},
		Proc{PID: 5010, Parent: 5000, Path: chrome, Start: 101},
		Proc{PID: 5020, Parent: 5000, Path: chrome, Start: 102},
		Proc{PID: 5030, Parent: 5020, Path: chrome, Start: 103},
	)
	for _, pid := range []uint32{5000, 5010, 5020, 5030} {
		if got := rule.Root(tb, pid); got != 5000 {
			t.Fatalf("root of %d is %d, want the browser 5000", pid, got)
		}
	}
	if got := rule.Roots(tb, "chrome.exe", 0); !reflect.DeepEqual(got, []uint32{5000}) {
		t.Fatalf("roots %v", got)
	}
}

func TestRootOfAWebViewHost(t *testing.T) {
	teams := `C:\Program Files\WindowsApps\MSTeams_25\ms-teams.exe`
	wv := pfx + `Microsoft\EdgeWebView\Application\131.0\msedgewebview2.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 7000, Parent: 4000, Path: teams, Start: 200},
		Proc{PID: 7100, Parent: 7000, Path: wv, Start: 201},
		Proc{PID: 7110, Parent: 7100, Path: wv, Start: 202},
		Proc{PID: 7120, Parent: 7100, Path: wv, Start: 203},
		Proc{PID: 8000, Parent: 4000, Path: win + `SystemApps\Widgets.exe`, Start: 300},
	)
	if got := rule.Root(tb, 7120); got != 7000 {
		t.Fatalf("the web view's sound belongs to %d, want the host program 7000", got)
	}
	progs := rule.Programs(tb, []Session{{PID: 7120, Active: true, Peak: 0.4}, {PID: 7110, Peak: 0.1}}, 1)
	if len(progs) != 1 || progs[0].File != "ms-teams.exe" || !progs[0].Active || progs[0].Level != 0.4 || !reflect.DeepEqual(progs[0].Roots, []uint32{7000}) {
		t.Fatalf("programs %+v", progs)
	}
}

func TestRootOfAnElectronProgram(t *testing.T) {
	slack := `C:\Users\u\AppData\Local\slack\app-4.41.105\slack.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 6000, Parent: 4000, Path: slack, Start: 50},
		Proc{PID: 6001, Parent: 6000, Path: slack, Start: 51},
		Proc{PID: 6002, Parent: 6000, Path: slack, Start: 52},
	)
	if got := rule.Root(tb, 6002); got != 6000 {
		t.Fatalf("root %d", got)
	}
}

func TestHelperInTheProgramsFolder(t *testing.T) {
	zoom := `C:\Users\u\AppData\Roaming\Zoom\bin\Zoom.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 3000, Parent: 4000, Path: zoom, Start: 20},
		Proc{PID: 3100, Parent: 3000, Path: `C:\Users\u\AppData\Roaming\Zoom\bin\CptHost.exe`, Start: 21},
		Proc{PID: 3200, Parent: 3000, Path: `C:\Users\u\AppData\Roaming\Zoom\bin\aomhost\aomhost64.exe`, Start: 22},
	)
	if got := rule.Root(tb, 3100); got != 3000 {
		t.Fatalf("a helper in the same folder belongs to the program, root %d", got)
	}
	if got := rule.Root(tb, 3200); got != 3200 {
		t.Fatalf("a program in another folder is its own program, root %d", got)
	}
}

func TestTwoCopiesOfOneProgram(t *testing.T) {
	ff := pf + `Mozilla Firefox\firefox.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 100, Parent: 4000, Path: ff, Start: 30},
		Proc{PID: 101, Parent: 100, Path: ff, Start: 31},
		Proc{PID: 200, Parent: 4000, Path: ff, Start: 40},
		Proc{PID: 201, Parent: 200, Path: ff, Start: 41},
	)
	if rule.Root(tb, 101) != 100 || rule.Root(tb, 201) != 200 {
		t.Fatal("each copy is its own tree")
	}
	if got := rule.Roots(tb, "FIREFOX.EXE", 0); !reflect.DeepEqual(got, []uint32{100, 200}) {
		t.Fatalf("roots %v, want both copies", got)
	}
	progs := rule.Programs(tb, []Session{{PID: 201, Active: true}, {PID: 101}}, 0)
	if len(progs) != 1 || !reflect.DeepEqual(progs[0].Roots, []uint32{100, 200}) || progs[0].State() != StatePlay {
		t.Fatalf("both copies make one program: %+v", progs)
	}
}

func TestClimbStops(t *testing.T) {
	app := pf + `App\app.exe`
	tb := table(
		Proc{PID: 900, Parent: 4, Path: win + `System32\svchost.exe`, Start: 1},
		Proc{PID: 10, Parent: 900, Path: app, Start: 50},
		Proc{PID: 20, Parent: 30, Path: app, Start: 60},
		Proc{PID: 30, Parent: 0, Path: app, Start: 70},
		Proc{PID: 40, Parent: 41, Path: app, Start: 80},
		Proc{PID: 41, Parent: 40, Path: app, Start: 80},
		Proc{PID: 50, Parent: 999, Path: app, Start: 90},
		Proc{PID: 60, Parent: 61, Path: pf + `Other\other.exe`, Start: 90},
		Proc{PID: 61, Parent: 4000, Path: win + `System32\cmd.exe`, Start: 80},
	)
	if rule.Root(tb, 10) != 10 {
		t.Fatal("a system parent is not part of the program")
	}
	if rule.Root(tb, 20) != 20 {
		t.Fatal("a parent started later is another process that reused the number")
	}
	if r := rule.Root(tb, 40); r != 40 && r != 41 {
		t.Fatalf("a loop must end, root %d", r)
	}
	if rule.Root(tb, 50) != 50 {
		t.Fatal("a parent that is gone ends the climb")
	}
	if rule.Root(tb, 60) != 60 {
		t.Fatal("a shell that started a program is not part of it")
	}
	if rule.Root(tb, 12345) != 12345 {
		t.Fatal("an unknown process is its own root")
	}
}

func TestOwnProcessIsLeftOut(t *testing.T) {
	me := `C:\HoldToType\holdtotype.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 77, Parent: 4000, Path: me, Start: 20},
		Proc{PID: 78, Parent: 4000, Path: me, Start: 30},
	)
	if got := rule.Roots(tb, "holdtotype.exe", 77); !reflect.DeepEqual(got, []uint32{78}) {
		t.Fatalf("roots %v, the own process must be left out", got)
	}
	progs := rule.Programs(tb, []Session{{PID: 77, Active: true}, {PID: 78}}, 77)
	if len(progs) != 1 || progs[0].Active || !reflect.DeepEqual(progs[0].Roots, []uint32{78}) {
		t.Fatalf("programs %+v", progs)
	}
}

func TestProgramsAndRemembered(t *testing.T) {
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 1, Parent: 4000, Path: pf + `B\b.exe`, Start: 20},
		Proc{PID: 2, Parent: 4000, Path: pf + `A\a.exe`, Start: 20},
	)
	progs := rule.Programs(tb, []Session{{PID: 0, Active: true}, {PID: 1, Active: true, Peak: 0.2}, {PID: 2}, {PID: 3, Active: true}}, 0)
	if len(progs) != 2 || progs[0].File != "a.exe" || progs[1].File != "b.exe" {
		t.Fatalf("programs %+v", progs)
	}
	if progs[0].State() != StateQuiet || progs[1].State() != StatePlay {
		t.Fatalf("states %s %s", progs[0].State(), progs[1].State())
	}
	all := WithRemembered(progs, Apps{"B.EXE", "zoom.exe"})
	if len(all) != 3 || all[2].File != "zoom.exe" || all[2].State() != StateGone {
		t.Fatalf("remembered %+v", all)
	}
}
