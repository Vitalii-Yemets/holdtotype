package listen

import "math"

const (
	tallyFrameMs = 20
	tallyFloor   = 33
)

type Tally struct {
	rate   int
	Bytes  int64
	Peak   int
	Frames int64
	Loud   int64
	part   []int16
}

func NewTally(rate int) *Tally { return &Tally{rate: rate} }

func (t *Tally) Add(pcm []byte) {
	t.Bytes += int64(len(pcm))
	frame := t.rate * tallyFrameMs / 1000
	for i := 0; i+1 < len(pcm); i += 2 {
		t.part = append(t.part, int16(uint16(pcm[i])|uint16(pcm[i+1])<<8))
		if len(t.part) == frame {
			t.close()
		}
	}
}

func (t *Tally) close() {
	peak := 0
	for _, v := range t.part {
		a := int(v)
		if a < 0 {
			a = -a
		}
		if a > peak {
			peak = a
		}
	}
	t.Frames++
	if peak >= tallyFloor {
		t.Loud++
	}
	if peak > t.Peak {
		t.Peak = peak
	}
	t.part = t.part[:0]
}

func (t *Tally) Seconds() float64 {
	if t.rate == 0 {
		return 0
	}
	return float64(t.Bytes) / float64(2*t.rate)
}

func (t *Tally) LoudShare() float64 {
	if t.Frames == 0 {
		return 0
	}
	return float64(t.Loud) / float64(t.Frames)
}

func (t *Tally) PeakDBFS() float64 {
	if t.Peak <= 0 {
		return math.Inf(-1)
	}
	return 20 * math.Log10(float64(t.Peak)/32768)
}
