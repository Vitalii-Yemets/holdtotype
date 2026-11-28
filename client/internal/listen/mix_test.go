package listen

import (
	"math"
	"testing"
	"time"
)

const rate = 16000

func tone(n int, amp float64, freq float64, phase int) []byte {
	out := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		v := int16(amp * math.Sin(2*math.Pi*freq*float64(i+phase)/rate))
		out[2*i] = byte(uint16(v))
		out[2*i+1] = byte(uint16(v) >> 8)
	}
	return out
}

func level(n int, v int16) []byte {
	out := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		out[2*i] = byte(uint16(v))
		out[2*i+1] = byte(uint16(v) >> 8)
	}
	return out
}

func samples(pcm []byte) []int16 {
	out := make([]int16, len(pcm)/2)
	for i := range out {
		out[i] = int16(uint16(pcm[2*i]) | uint16(pcm[2*i+1])<<8)
	}
	return out
}

func TestSoftClip(t *testing.T) {
	if SoftClip(1000) != 1000 || SoftClip(-20000) != -20000 || SoftClip(24575) != 24575 {
		t.Fatal("quiet and medium samples must pass unchanged")
	}
	prev := int16(0)
	for v := int32(0); v <= 4*32768; v += 37 {
		c := SoftClip(v)
		if c < prev {
			t.Fatalf("not monotonic at %d", v)
		}
		if c > 32767 {
			t.Fatalf("over full scale at %d", v)
		}
		if -SoftClip(-v) != c {
			t.Fatalf("not symmetric at %d", v)
		}
		prev = c
	}
	if SoftClip(65534) < 32000 {
		t.Fatal("a doubled full-scale sample must stay near full scale")
	}
	if SoftClip(math.MinInt32/2) != -32767 {
		t.Fatal("a huge negative sample must stop at full scale")
	}
}

func TestMixLevelsAddUp(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	m.Add("a")
	m.Add("b")
	m.Push("a", level(rate, 1000))
	m.Push("b", level(rate, 2000))
	out := samples(m.Mix(start.Add(500 * time.Millisecond)))
	if len(out) != rate/2 {
		t.Fatalf("%d samples for half a second", len(out))
	}
	for i, v := range out {
		if v != 3000 {
			t.Fatalf("sample %d is %d, want 1000 + 2000", i, v)
		}
	}
}

func TestMixDoesNotClipHarshly(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	for _, id := range []string{"a", "b"} {
		m.Add(id)
		m.Push(id, tone(rate, 24000, 440, 0))
	}
	out := samples(m.Mix(start.Add(time.Second)))
	in := samples(tone(rate, 24000, 440, 0))
	for i := 1; i < len(out); i++ {
		d := math.Abs(float64(out[i]) - float64(out[i-1]))
		raw := 2 * math.Abs(float64(in[i])-float64(in[i-1]))
		if d > raw+1 {
			t.Fatalf("sample %d jumps by %.0f, the sum of the sources only by %.0f", i, d, raw)
		}
		if i > 1 && out[i] == math.MaxInt16 && out[i-1] == math.MaxInt16 && out[i-2] == math.MaxInt16 {
			t.Fatal("three samples flat at full scale: hard clipping")
		}
	}
	if m.Clipped() == 0 {
		t.Fatal("two loud tones must reach the soft limiter")
	}
}

func TestMixSourcesJoinAndLeave(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	m.Add("a")
	m.Push("a", level(rate/2, 100))
	out := samples(m.Mix(start.Add(250 * time.Millisecond)))
	if len(out) != rate/4 || out[0] != 100 {
		t.Fatalf("one source: %d samples, first %d", len(out), out[0])
	}
	m.Add("b")
	m.Push("b", level(rate/4, 10))
	m.Push("a", level(rate/4, 100))
	out = samples(m.Mix(start.Add(500 * time.Millisecond)))
	if out[0] != 110 {
		t.Fatalf("after b joined the first sample is %d, want 110", out[0])
	}
	m.Remove("a")
	m.Push("b", level(rate/4, 10))
	out = samples(m.Mix(start.Add(750 * time.Millisecond)))
	if len(out) != rate/4 || out[len(out)-1] != 10 {
		t.Fatalf("after a left: %d samples, last %d", len(out), out[len(out)-1])
	}
	m.Remove("b")
	out = samples(m.Mix(start.Add(time.Second)))
	if len(out) != rate/4 || out[0] != 0 || out[len(out)-1] != 0 {
		t.Fatal("with no source the mix is silence at the same pace")
	}
	if m.Has("a") || len(m.IDs()) != 0 {
		t.Fatal("sources were not removed")
	}
}

func TestMixWaitsForAShortPrefill(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	m.Add("a")
	m.Push("a", level(rate*20/1000, 500))
	out := samples(m.Mix(start.Add(100 * time.Millisecond)))
	if out[0] != 0 {
		t.Fatal("a source with less than the prefill must not play yet")
	}
	m.Push("a", level(rate*100/1000, 500))
	out = samples(m.Mix(start.Add(300 * time.Millisecond)))
	if out[0] != 500 || out[len(out)-1] != 0 {
		t.Fatal("after the prefill the source plays until it runs out")
	}
	st := m.Stats()
	if len(st) != 1 || st[0].Under != 1 {
		t.Fatalf("stats %+v, want one underrun", st)
	}
}

func TestMixKeepsPaceOverALongRun(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	m.Add("fast")
	m.Add("slow")
	m.Add("jitter")
	var made int
	fastAcc, slowAcc := 0.0, 0.0
	for tick := 1; tick <= 36000; tick++ {
		now := start.Add(time.Duration(tick) * 100 * time.Millisecond)
		fastAcc += rate / 10 * 1.003
		slowAcc += rate / 10 * 0.997
		nf, ns := int(fastAcc), int(slowAcc)
		fastAcc -= float64(nf)
		slowAcc -= float64(ns)
		m.Push("fast", level(nf, 10))
		m.Push("slow", level(ns, 20))
		if tick%3 == 0 {
			m.Push("jitter", level(rate*3/10, 30))
		}
		made += len(m.Mix(now)) / 2
	}
	if want := 3600 * rate; made != want {
		t.Fatalf("made %d samples in an hour, want %d: the mix must follow the clock", made, want)
	}
	for _, s := range m.Stats() {
		if s.Backlog > rate*400/1000 {
			t.Fatalf("%s has %d samples waiting after an hour: the streams drift apart", s.ID, s.Backlog)
		}
	}
}

func TestMixAfterAStall(t *testing.T) {
	start := time.Unix(1000, 0)
	m := NewMixer(rate, start)
	out := m.Mix(start.Add(time.Minute))
	if len(out) != 2*2*rate {
		t.Fatalf("after a stall %d bytes, want two seconds at most", len(out))
	}
	if out := m.Mix(start.Add(time.Minute + 100*time.Millisecond)); len(out) != 2*rate/10 {
		t.Fatalf("after the stall the pace is %d bytes per 100 ms", len(out))
	}
}
