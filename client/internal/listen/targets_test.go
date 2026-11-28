package listen

import (
	"reflect"
	"testing"
	"time"
)

const chromeExe = pf + `Google\Chrome\Application\chrome.exe`

func browser() Table {
	return table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 5000, Parent: 4000, Path: chromeExe, Start: 100},
		Proc{PID: 5010, Parent: 5000, Path: chromeExe, Start: 101},
		Proc{PID: 5040, Parent: 5000, Path: chromeExe, Start: 104},
		Proc{PID: 5050, Parent: 5000, Path: chromeExe, Start: 105},
	)
}

func TestPlanBrowserIsHeardThroughItsSoundService(t *testing.T) {
	plan := rule.Plan(browser(), []Session{{PID: 5040, Active: true}}, Apps{"chrome.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 5040, File: "chrome.exe"}}) || len(plan.Together) != 0 || len(plan.Within) != 0 {
		t.Fatalf("plan %+v, want the sound service alone", plan)
	}
}

func TestPlanProgramOpenedFromTheBrowser(t *testing.T) {
	tb := browser()
	tb[3000] = Proc{PID: 3000, Parent: 5000, Path: `C:\Users\u\AppData\Roaming\Zoom\bin\Zoom.exe`, Start: 200}
	sessions := []Session{{PID: 5040, Active: true}, {PID: 3000, Active: true}}
	plan := rule.Plan(tb, sessions, Apps{"chrome.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 5040, File: "chrome.exe"}}) || len(plan.Together) != 0 {
		t.Fatalf("plan %+v, a program started by the browser's main process is neither heard nor heard together", plan)
	}
	plan = rule.Plan(tb, sessions, Apps{"chrome.exe", "zoom.exe"}, 1, nil, nil)
	want := []Target{{PID: 3000, File: "Zoom.exe"}, {PID: 5040, File: "chrome.exe"}}
	if !reflect.DeepEqual(plan.Targets, want) || len(plan.Within) != 0 || len(plan.Together) != 0 {
		t.Fatalf("plan %+v, want both, neither inside the other", plan)
	}
}

func TestPlanShellThatStartedAShell(t *testing.T) {
	ps := win + `System32\WindowsPowerShell\v1.0\powershell.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 30740, Parent: 4000, Path: ps, Start: 100},
		Proc{PID: 29932, Parent: 30740, Path: ps, Start: 112},
	)
	plan := rule.Plan(tb, []Session{{PID: 29932, Active: true}}, Apps{"powershell.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 29932, File: "powershell.exe"}}) || len(plan.Within) != 0 {
		t.Fatalf("plan %+v, want only the shell that plays", plan)
	}
}

func TestPlanOneCapturePerTree(t *testing.T) {
	app := pf + `App\app.exe`
	tool := pf + `Tool\tool.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 100, Parent: 4000, Path: app, Start: 20},
		Proc{PID: 101, Parent: 100, Path: app, Start: 21},
		Proc{PID: 102, Parent: 101, Path: app, Start: 22},
	)
	plan := rule.Plan(tb, []Session{{PID: 102}, {PID: 100, Active: true}}, Apps{"app.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 100, File: "app.exe"}}) || !reflect.DeepEqual(plan.Within, map[uint32]uint32{102: 100}) {
		t.Fatalf("plan %+v, want the main process alone", plan)
	}
	tb[200] = Proc{PID: 200, Parent: 102, Path: tool, Start: 30}
	tb[201] = Proc{PID: 201, Parent: 200, Path: tool, Start: 31}
	plan = rule.Plan(tb, []Session{{PID: 102, Active: true}, {PID: 201, Active: true}}, Apps{"tool.exe", "app.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 102, File: "app.exe"}}) || !reflect.DeepEqual(plan.Within, map[uint32]uint32{201: 102}) {
		t.Fatalf("plan %+v, want the outer sound process alone", plan)
	}
	if len(plan.Together) != 0 {
		t.Fatalf("a chosen program inside another one's tree is not heard together: %+v", plan.Together)
	}
}

func TestPlanHeardTogether(t *testing.T) {
	tb := browser()
	tb[6000] = Proc{PID: 6000, Parent: 5040, Path: pf + `Other\other.exe`, Start: 300}
	tb[6001] = Proc{PID: 6001, Parent: 6000, Path: pf + `Other\helper.exe`, Start: 301}
	sessions := []Session{{PID: 5040, Active: true}, {PID: 6001, Active: true}, {PID: 6001}}
	plan := rule.Plan(tb, sessions, Apps{"chrome.exe"}, 1, nil, nil)
	want := []Together{{File: "other.exe", PID: 6001, With: "chrome.exe", Through: 5040}}
	if !reflect.DeepEqual(plan.Together, want) || !reflect.DeepEqual(plan.Targets, []Target{{PID: 5040, File: "chrome.exe"}}) {
		t.Fatalf("plan %+v, the program started by the sound process is heard together with the browser", plan)
	}
}

func TestPlanRemembersATargetWhileItLives(t *testing.T) {
	apps := Apps{"chrome.exe"}
	first := rule.Plan(browser(), []Session{{PID: 5040, Active: true}}, apps, 1, nil, nil)
	if !reflect.DeepEqual(first.Remember, []Remembered{{PID: 5040, Start: 104, Exe: "chrome.exe", File: "chrome.exe"}}) {
		t.Fatalf("remember %+v", first.Remember)
	}
	later := rule.Plan(browser(), nil, apps, 1, first.Remember, nil)
	if !reflect.DeepEqual(later.Targets, []Target{{PID: 5040, File: "chrome.exe"}}) || !reflect.DeepEqual(later.Remember, first.Remember) {
		t.Fatalf("plan %+v, a target stays after its session is gone", later)
	}
	gone := browser()
	delete(gone, 5040)
	if p := rule.Plan(gone, nil, apps, 1, first.Remember, nil); len(p.Targets) != 0 || len(p.Remember) != 0 {
		t.Fatalf("plan %+v, a process that is gone is forgotten", p)
	}
	reused := browser()
	reused[5040] = Proc{PID: 5040, Parent: 5000, Path: chromeExe, Start: 900}
	if p := rule.Plan(reused, nil, apps, 1, first.Remember, nil); len(p.Targets) != 0 || len(p.Remember) != 0 {
		t.Fatalf("plan %+v, a number that now belongs to a process started at another time is forgotten", p)
	}
	reused[5040] = Proc{PID: 5040, Parent: 5000, Path: pf + `Other\other.exe`, Start: 104}
	if p := rule.Plan(reused, nil, apps, 1, first.Remember, nil); len(p.Targets) != 0 || len(p.Remember) != 0 {
		t.Fatalf("plan %+v, a number that now belongs to another file is forgotten", p)
	}
	if p := rule.Plan(browser(), nil, Apps{"zoom.exe"}, 1, first.Remember, nil); len(p.Targets) != 0 || len(p.Remember) != 0 {
		t.Fatalf("plan %+v, a program switched off is forgotten", p)
	}
}

func TestPlanAncestryGuards(t *testing.T) {
	app := pf + `App\app.exe`
	tb := table(
		Proc{PID: 20, Parent: 30, Path: app, Start: 60},
		Proc{PID: 30, Parent: 4000, Path: app, Start: 70},
		Proc{PID: 40, Parent: 41, Path: app, Start: 80},
		Proc{PID: 41, Parent: 40, Path: app, Start: 80},
		Proc{PID: 42, Parent: 41, Path: app, Start: 81},
	)
	plan := rule.Plan(tb, []Session{{PID: 20, Active: true}, {PID: 30, Active: true}}, Apps{"app.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 20, File: "app.exe"}, {PID: 30, File: "app.exe"}}) {
		t.Fatalf("plan %+v, a parent started later only reused the number and holds nothing", plan)
	}
	done := make(chan Plan, 1)
	go func() {
		done <- rule.Plan(tb, []Session{{PID: 40}, {PID: 41}, {PID: 42}}, Apps{"app.exe"}, 1, nil, nil)
	}()
	select {
	case p := <-done:
		if len(p.Targets) == 0 || p.Within[42] == 0 {
			t.Fatalf("plan %+v, a cycle must not leave the program unheard", p)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a cycle in the table must end")
	}
}

func TestPlanTwoCopiesOfOneProgram(t *testing.T) {
	ff := pf + `Mozilla Firefox\firefox.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 100, Parent: 4000, Path: ff, Start: 30},
		Proc{PID: 101, Parent: 100, Path: ff, Start: 31},
		Proc{PID: 200, Parent: 4000, Path: ff, Start: 40},
		Proc{PID: 201, Parent: 200, Path: ff, Start: 41},
	)
	plan := rule.Plan(tb, []Session{{PID: 201, Active: true}, {PID: 101}}, Apps{"FIREFOX.EXE"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 101, File: "firefox.exe"}, {PID: 201, File: "firefox.exe"}}) {
		t.Fatalf("plan %+v, want both copies", plan)
	}
}

func TestPlanNeverTheOwnProcess(t *testing.T) {
	me := `C:\HoldToType\holdtotype.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 77, Parent: 4000, Path: me, Start: 20},
		Proc{PID: 78, Parent: 4000, Path: me, Start: 30},
	)
	mem := []Remembered{{PID: 77, Start: 20, Exe: "holdtotype.exe", File: "holdtotype.exe"}}
	plan := rule.Plan(tb, []Session{{PID: 77, Active: true}, {PID: 78}}, Apps{"holdtotype.exe"}, 77, mem, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 78, File: "holdtotype.exe"}}) || len(plan.Remember) != 1 {
		t.Fatalf("plan %+v, the own process must be left out", plan)
	}
}

func TestPlanWebViewHost(t *testing.T) {
	teams := `C:\Program Files\WindowsApps\MSTeams_25\ms-teams.exe`
	wv := pfx + `Microsoft\EdgeWebView\Application\131.0\msedgewebview2.exe`
	tb := table(
		Proc{PID: 4000, Parent: 900, Path: win + `explorer.exe`, Start: 10},
		Proc{PID: 7000, Parent: 4000, Path: teams, Start: 200},
		Proc{PID: 7100, Parent: 7000, Path: wv, Start: 201},
		Proc{PID: 7110, Parent: 7100, Path: wv, Start: 202},
		Proc{PID: 7120, Parent: 7100, Path: wv, Start: 203},
	)
	plan := rule.Plan(tb, []Session{{PID: 7120, Active: true}}, Apps{"ms-teams.exe"}, 1, nil, nil)
	if !reflect.DeepEqual(plan.Targets, []Target{{PID: 7120, File: "ms-teams.exe"}}) {
		t.Fatalf("plan %+v, want the web view's sound process for the host program", plan)
	}
	if p := rule.Plan(tb, []Session{{PID: 7120, Active: true}}, Apps{"msedgewebview2.exe"}, 1, nil, nil); len(p.Targets) != 0 {
		t.Fatalf("plan %+v, the web view is not a program of its own", p)
	}
}

func TestPlanSkipsWhatCannotBeOpened(t *testing.T) {
	sessions := []Session{{PID: 5000}, {PID: 5040, Active: true}}
	if p := rule.Plan(browser(), sessions, Apps{"chrome.exe"}, 1, nil, nil); !reflect.DeepEqual(p.Targets, []Target{{PID: 5000, File: "chrome.exe"}}) {
		t.Fatalf("plan %+v, want the main process", p)
	}
	p := rule.Plan(browser(), sessions, Apps{"chrome.exe"}, 1, nil, map[uint32]bool{5000: true})
	if !reflect.DeepEqual(p.Targets, []Target{{PID: 5040, File: "chrome.exe"}}) || len(p.Remember) != 2 {
		t.Fatalf("plan %+v, a process that cannot be opened now covers nothing and is still remembered", p)
	}
}

func TestPairsNameEachPairOnce(t *testing.T) {
	list := []Together{
		{File: "a.exe", PID: 1, With: "c.exe", Through: 9},
		{File: "A.EXE", PID: 2, With: "c.exe", Through: 9},
		{File: "b.exe", PID: 3, With: "c.exe", Through: 9},
	}
	want := []Together{list[0], list[2]}
	if got := pairs(list); !reflect.DeepEqual(got, want) {
		t.Fatalf("pairs %+v", got)
	}
}
