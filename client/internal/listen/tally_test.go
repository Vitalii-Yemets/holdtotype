package listen

import (
	"math"
	"testing"
)

func TestTally(t *testing.T) {
	tl := NewTally(rate)
	tl.Add(level(rate/2, 0))
	tl.Add(level(rate/2, 3277))
	if tl.Bytes != 2*rate || tl.Seconds() != 1 {
		t.Fatalf("bytes %d, seconds %.2f", tl.Bytes, tl.Seconds())
	}
	if tl.Frames != 50 || tl.Loud != 25 || tl.LoudShare() != 0.5 {
		t.Fatalf("frames %d, loud %d", tl.Frames, tl.Loud)
	}
	if tl.Peak != 3277 || math.Abs(tl.PeakDBFS()+20) > 0.01 {
		t.Fatalf("peak %d, %.2f dBFS", tl.Peak, tl.PeakDBFS())
	}
	empty := NewTally(rate)
	if empty.LoudShare() != 0 || !math.IsInf(empty.PeakDBFS(), -1) {
		t.Fatal("an empty tally says nothing was heard")
	}
	odd := NewTally(rate)
	odd.Add([]byte{1})
	odd.Add(level(10, -32768))
	if odd.Frames != 0 || odd.Bytes != 21 {
		t.Fatal("a part of a frame is not counted yet")
	}
}
