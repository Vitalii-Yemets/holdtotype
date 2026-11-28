package listen

import (
	"math"
	"sort"
	"time"
)

const (
	clipKnee = 0.75 * 32767
	fullS16  = 32767
)

type mixSource struct {
	buf     []int16
	primed  bool
	under   int64
	trimmed int64
	pushed  int64
	taken   int64
	peak    int16
}

type MixStats struct {
	ID      string
	Pushed  int64
	Taken   int64
	Under   int64
	Trimmed int64
	Backlog int
	Peak    int16
}

type Mixer struct {
	rate    int
	prefill int
	keep    int
	high    int
	maxStep int
	start   time.Time
	made    int64
	srcs    map[string]*mixSource
	clipped int64
}

func NewMixer(rate int, now time.Time) *Mixer {
	return &Mixer{
		rate:    rate,
		prefill: rate * 100 / 1000,
		keep:    rate * 120 / 1000,
		high:    rate * 300 / 1000,
		maxStep: rate * 2,
		start:   now,
		srcs:    map[string]*mixSource{},
	}
}

func (m *Mixer) Add(id string) {
	if _, ok := m.srcs[id]; !ok {
		m.srcs[id] = &mixSource{}
	}
}

func (m *Mixer) Remove(id string) { delete(m.srcs, id) }

func (m *Mixer) Has(id string) bool {
	_, ok := m.srcs[id]
	return ok
}

func (m *Mixer) IDs() []string {
	out := make([]string, 0, len(m.srcs))
	for id := range m.srcs {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (m *Mixer) Push(id string, pcm []byte) {
	s := m.srcs[id]
	if s == nil || len(pcm) < 2 {
		return
	}
	n := len(pcm) / 2
	for i := 0; i < n; i++ {
		v := int16(uint16(pcm[2*i]) | uint16(pcm[2*i+1])<<8)
		s.buf = append(s.buf, v)
		a := v
		if a < 0 {
			if a == math.MinInt16 {
				a = math.MaxInt16
			} else {
				a = -a
			}
		}
		if a > s.peak {
			s.peak = a
		}
	}
	s.pushed += int64(n)
	if limit := m.high * 8; len(s.buf) > limit {
		drop := len(s.buf) - m.keep
		s.buf = append(s.buf[:0], s.buf[drop:]...)
		s.trimmed += int64(drop)
	}
}

func (m *Mixer) due(now time.Time) int {
	want := int64(now.Sub(m.start)) * int64(m.rate) / int64(time.Second)
	d := want - m.made
	if d <= 0 {
		return 0
	}
	if d > int64(m.maxStep) {
		m.made = want - int64(m.maxStep)
		d = int64(m.maxStep)
	}
	return int(d)
}

func (m *Mixer) Mix(now time.Time) []byte {
	n := m.due(now)
	if n == 0 {
		return nil
	}
	acc := make([]int32, n)
	for _, s := range m.srcs {
		m.take(s, acc)
	}
	out := make([]byte, 2*n)
	for i, v := range acc {
		c := SoftClip(v)
		if int32(c) != v {
			m.clipped++
		}
		out[2*i] = byte(uint16(c))
		out[2*i+1] = byte(uint16(c) >> 8)
	}
	m.made += int64(n)
	return out
}

func (m *Mixer) take(s *mixSource, acc []int32) {
	n := len(acc)
	if !s.primed {
		if len(s.buf) < m.prefill {
			return
		}
		s.primed = true
	}
	if len(s.buf) > m.high {
		extra := len(s.buf) - m.keep
		if lim := n / 25; extra > lim {
			extra = lim
		}
		src := n + extra
		if src > len(s.buf) {
			src = len(s.buf)
		}
		for i := 0; i < n; i++ {
			acc[i] += int32(s.buf[i*src/n])
		}
		s.trimmed += int64(src - n)
		s.taken += int64(n)
		s.buf = append(s.buf[:0], s.buf[src:]...)
		return
	}
	k := n
	if k > len(s.buf) {
		k = len(s.buf)
		s.under++
		s.primed = false
	}
	for i := 0; i < k; i++ {
		acc[i] += int32(s.buf[i])
	}
	s.taken += int64(k)
	s.buf = append(s.buf[:0], s.buf[k:]...)
}

func (m *Mixer) Stats() []MixStats {
	out := make([]MixStats, 0, len(m.srcs))
	for _, id := range m.IDs() {
		s := m.srcs[id]
		out = append(out, MixStats{ID: id, Pushed: s.pushed, Taken: s.taken, Under: s.under, Trimmed: s.trimmed, Backlog: len(s.buf), Peak: s.peak})
	}
	return out
}

func (m *Mixer) Clipped() int64 { return m.clipped }

func SoftClip(v int32) int16 {
	x := float64(v)
	a := math.Abs(x)
	if a <= clipKnee {
		return int16(v)
	}
	room := fullS16 - clipKnee
	y := clipKnee + room*math.Tanh((a-clipKnee)/room)
	if y > fullS16 {
		y = fullS16
	}
	if x < 0 {
		return int16(-math.Round(y))
	}
	return int16(math.Round(y))
}
