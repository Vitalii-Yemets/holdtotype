package listen

import (
	"sort"
	"strings"
)

type Target struct {
	PID  uint32
	File string
}

type Remembered struct {
	PID   uint32
	Start int64
	Exe   string
	File  string
}

type Together struct {
	File    string
	PID     uint32
	With    string
	Through uint32
}

type Plan struct {
	Targets  []Target
	Together []Together
	Within   map[uint32]uint32
	Remember []Remembered
}

func (r Rule) program(t Table, pid, self uint32) (Proc, bool) {
	if pid == 0 || pid == self {
		return Proc{}, false
	}
	root := r.Root(t, pid)
	if root == self {
		return Proc{}, false
	}
	rp, ok := t[root]
	if !ok || FileOf(rp.Path) == "" {
		return Proc{}, false
	}
	return rp, true
}

func ancestors(t Table, pid uint32) []uint32 {
	cur, ok := t[pid]
	if !ok {
		return nil
	}
	seen := map[uint32]bool{pid: true}
	var out []uint32
	for {
		pp := cur.Parent
		if pp == pid {
			return nil
		}
		par, ok := t[pp]
		if !ok || pp == 0 || seen[pp] || (cur.Start > 0 && par.Start > 0 && par.Start > cur.Start) {
			return out
		}
		seen[pp] = true
		out = append(out, pp)
		cur = par
	}
}

func (r Rule) Plan(t Table, sessions []Session, apps Apps, self uint32, mem []Remembered, skip map[uint32]bool) Plan {
	cand := map[uint32]Remembered{}
	for _, s := range sessions {
		rp, ok := r.program(t, s.PID, self)
		if !ok || !apps.Has(FileOf(rp.Path)) {
			continue
		}
		p := t[s.PID]
		cand[s.PID] = Remembered{PID: s.PID, Start: p.Start, Exe: key(p.Path), File: FileOf(rp.Path)}
	}
	for _, m := range mem {
		p, alive := t[m.PID]
		if _, have := cand[m.PID]; have || !alive || m.PID == 0 || m.PID == self {
			continue
		}
		if p.Start != m.Start || key(p.Path) != m.Exe || !apps.Has(m.File) {
			continue
		}
		cand[m.PID] = m
	}
	covers := func(pid uint32) bool {
		_, ok := cand[pid]
		return ok && !skip[pid]
	}
	plan := Plan{Within: map[uint32]uint32{}}
	files := map[uint32]string{}
	for pid, c := range cand {
		plan.Remember = append(plan.Remember, c)
		var top uint32
		for _, a := range ancestors(t, pid) {
			if covers(a) {
				top = a
			}
		}
		switch {
		case top != 0:
			plan.Within[pid] = top
		case !skip[pid]:
			plan.Targets = append(plan.Targets, Target{PID: pid, File: c.File})
			files[pid] = c.File
		}
	}
	seen := map[uint32]bool{}
	for _, s := range sessions {
		if seen[s.PID] {
			continue
		}
		seen[s.PID] = true
		rp, ok := r.program(t, s.PID, self)
		if !ok || apps.Has(FileOf(rp.Path)) {
			continue
		}
		for _, a := range ancestors(t, s.PID) {
			if f, ok := files[a]; ok {
				plan.Together = append(plan.Together, Together{File: FileOf(rp.Path), PID: s.PID, With: f, Through: a})
				break
			}
		}
	}
	sort.Slice(plan.Targets, func(i, j int) bool { return plan.Targets[i].PID < plan.Targets[j].PID })
	sort.Slice(plan.Remember, func(i, j int) bool { return plan.Remember[i].PID < plan.Remember[j].PID })
	sort.Slice(plan.Together, func(i, j int) bool {
		a, b := plan.Together[i], plan.Together[j]
		if !strings.EqualFold(a.File, b.File) {
			return strings.ToLower(a.File) < strings.ToLower(b.File)
		}
		if !strings.EqualFold(a.With, b.With) {
			return strings.ToLower(a.With) < strings.ToLower(b.With)
		}
		return a.PID < b.PID
	})
	return plan
}

func pairs(list []Together) []Together {
	var out []Together
	seen := map[string]bool{}
	for _, x := range list {
		k := strings.ToLower(x.File + "|" + x.With)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, x)
	}
	return out
}
