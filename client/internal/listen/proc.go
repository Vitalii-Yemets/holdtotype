package listen

import (
	"sort"
	"strings"
)

type Proc struct {
	PID    uint32
	Parent uint32
	Path   string
	Start  int64
}

type Table map[uint32]Proc

var hostFiles = map[string]bool{
	"msedgewebview2.exe": true,
}

var stopFiles = map[string]bool{
	"explorer.exe":             true,
	"svchost.exe":              true,
	"services.exe":             true,
	"wininit.exe":              true,
	"winlogon.exe":             true,
	"sihost.exe":               true,
	"runtimebroker.exe":        true,
	"applicationframehost.exe": true,
	"cmd.exe":                  true,
	"powershell.exe":           true,
	"pwsh.exe":                 true,
	"conhost.exe":              true,
	"windowsterminal.exe":      true,
	"taskmgr.exe":              true,
	"system":                   true,
	"smss.exe":                 true,
	"csrss.exe":                true,
	"userinit.exe":             true,
	"dllhost.exe":              true,
}

func key(path string) string { return strings.ToLower(FileOf(path)) }

func dirOf(path string) string {
	path = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(path), "/", `\`))
	if i := strings.LastIndex(path, `\`); i > 0 {
		return path[:i+1]
	}
	return ""
}

type Rule struct {
	System string
}

func (r Rule) system(path string) bool {
	if stopFiles[key(path)] {
		return true
	}
	sys := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(r.System), "/", `\`))
	if sys == "" {
		return false
	}
	if !strings.HasSuffix(sys, `\`) {
		sys += `\`
	}
	return strings.HasPrefix(dirOf(path), sys)
}

func (r Rule) belongs(child, parent Proc) bool {
	if parent.PID == 0 || parent.PID == child.PID {
		return false
	}
	if child.Start > 0 && parent.Start > 0 && parent.Start > child.Start {
		return false
	}
	if r.system(parent.Path) {
		return false
	}
	if key(child.Path) != "" && key(child.Path) == key(parent.Path) {
		return true
	}
	if hostFiles[key(child.Path)] {
		return true
	}
	pd, cd := dirOf(parent.Path), dirOf(child.Path)
	return pd != "" && pd == cd
}

func (r Rule) Root(t Table, pid uint32) uint32 {
	cur, ok := t[pid]
	if !ok {
		return pid
	}
	seen := map[uint32]bool{pid: true}
	for {
		par, ok := t[cur.Parent]
		if !ok || seen[par.PID] || !r.belongs(cur, par) {
			return cur.PID
		}
		seen[par.PID] = true
		cur = par
	}
}

func (r Rule) Roots(t Table, file string, self uint32) []uint32 {
	var out []uint32
	for pid, p := range t {
		if pid == 0 || pid == self || !strings.EqualFold(FileOf(p.Path), file) {
			continue
		}
		if r.Root(t, pid) == pid {
			out = append(out, pid)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

type Session struct {
	PID    uint32
	Active bool
	Peak   float32
}

type Program struct {
	File    string
	Path    string
	Roots   []uint32
	Active  bool
	Level   float32
	Running bool
}

const (
	StatePlay  = "play"
	StateQuiet = "quiet"
	StateGone  = "gone"
)

func (p Program) State() string {
	switch {
	case !p.Running:
		return StateGone
	case p.Active:
		return StatePlay
	}
	return StateQuiet
}

func (r Rule) Programs(t Table, sessions []Session, self uint32) []Program {
	byFile := map[string]*Program{}
	var order []string
	for _, s := range sessions {
		if s.PID == 0 || s.PID == self {
			continue
		}
		root := r.Root(t, s.PID)
		if root == self {
			continue
		}
		rp, ok := t[root]
		if !ok {
			continue
		}
		file := FileOf(rp.Path)
		if file == "" {
			continue
		}
		k := strings.ToLower(file)
		p := byFile[k]
		if p == nil {
			p = &Program{File: file, Path: rp.Path, Running: true}
			byFile[k] = p
			order = append(order, k)
		}
		if !hasPID(p.Roots, root) {
			p.Roots = append(p.Roots, root)
		}
		if s.Active {
			p.Active = true
		}
		if s.Peak > p.Level {
			p.Level = s.Peak
		}
	}
	out := make([]Program, 0, len(order))
	for _, k := range order {
		p := byFile[k]
		sort.Slice(p.Roots, func(i, j int) bool { return p.Roots[i] < p.Roots[j] })
		out = append(out, *p)
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].File) < strings.ToLower(out[j].File) })
	return out
}

func WithRemembered(progs []Program, apps Apps) []Program {
	out := append([]Program(nil), progs...)
	for _, a := range apps {
		found := false
		for _, p := range progs {
			if strings.EqualFold(p.File, a) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, Program{File: a})
		}
	}
	return out
}

func hasPID(list []uint32, pid uint32) bool {
	for _, x := range list {
		if x == pid {
			return true
		}
	}
	return false
}
