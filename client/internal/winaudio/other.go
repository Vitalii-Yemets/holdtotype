//go:build !windows

package winaudio

import (
	"errors"

	"holdtotype/internal/listen"
)

var errWindowsOnly = errors.New("the sound of one program is captured on Windows only")

type CaptureStats struct {
	Frames  int64
	Packets int64
	Silent  int64
	Dropped int64
}

type ProcCapture struct{}

func OpenProcess(uint32, int) (*ProcCapture, error) { return nil, errWindowsOnly }

func (c *ProcCapture) Take() []byte        { return nil }
func (c *ProcCapture) Alive() bool         { return false }
func (c *ProcCapture) Err() error          { return errWindowsOnly }
func (c *ProcCapture) Stats() CaptureStats { return CaptureStats{} }
func (c *ProcCapture) Close()              {}

func Capable() error { return errWindowsOnly }

func Sessions() ([]listen.Session, error) { return nil, errWindowsOnly }

func Levels() ([]listen.Session, error) { return nil, errWindowsOnly }

func Processes() (listen.Table, error) { return nil, errWindowsOnly }

func SystemRoot() string { return "" }

func Self() uint32 { return 0 }

func IconPNG(string, int) ([]byte, error) { return nil, errWindowsOnly }

type HiddenPlay struct {
	Seconds   float64
	VolumeSet float32
	MuteSet   bool
	Frames    int64
	BufferMs  int
}

func PlayHidden([]byte, int, bool, func(HiddenPlay)) (HiddenPlay, error) {
	return HiddenPlay{}, errWindowsOnly
}
