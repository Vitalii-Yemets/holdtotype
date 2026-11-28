package winaudio

import (
	"errors"
	"math"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type HiddenPlay struct {
	Seconds   float64
	VolumeSet float32
	MuteSet   bool
	Frames    int64
	BufferMs  int
}

func PlayHidden(pcm []byte, rate int, mute bool, started func(HiddenPlay)) (HiddenPlay, error) {
	var res HiddenPlay
	err := withCOM(func() error {
		en, err := newEnumerator()
		if err != nil {
			return err
		}
		defer release(en)
		var dev uintptr
		if hr := call(en, 4, eRender, 1, uintptr(unsafe.Pointer(&dev))); failed(hr) || dev == 0 {
			return hrError("no playback device", hr)
		}
		defer release(dev)
		var client uintptr
		if hr := call(dev, 3, uintptr(unsafe.Pointer(&iidAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&client))); failed(hr) || client == 0 {
			return hrError("the playback device cannot be opened", hr)
		}
		defer release(client)
		f := pcmFormat(rate)
		session, err := windows.GenerateGUID()
		if err != nil {
			return err
		}
		if hr := call(client, 3, shareShared, flagAutoConvertPCM|flagSRCDefault, 2000000, 0,
			uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&session))); failed(hr) {
			return hrError("the playback format is refused", hr)
		}
		var vol uintptr
		if hr := call(client, 14, uintptr(unsafe.Pointer(&iidSimpleVolume)), uintptr(unsafe.Pointer(&vol))); failed(hr) || vol == 0 {
			return hrError("the session volume cannot be reached", hr)
		}
		defer release(vol)
		if hr := call(vol, 3, uintptr(math.Float32bits(0)), 0); failed(hr) {
			return hrError("the session volume cannot be set to zero", hr)
		}
		if mute {
			if hr := call(vol, 5, 1, 0); failed(hr) {
				return hrError("the session cannot be muted", hr)
			}
		}
		var level float32
		call(vol, 4, uintptr(unsafe.Pointer(&level)))
		var muted int32
		call(vol, 6, uintptr(unsafe.Pointer(&muted)))
		res.VolumeSet, res.MuteSet = level, muted != 0
		if level != 0 {
			return errors.New("the session volume did not become zero, nothing is played")
		}
		var bufFrames uint32
		if hr := call(client, 4, uintptr(unsafe.Pointer(&bufFrames))); failed(hr) || bufFrames == 0 {
			return hrError("no playback buffer", hr)
		}
		res.BufferMs = int(bufFrames) * 1000 / rate
		var rc uintptr
		if hr := call(client, 14, uintptr(unsafe.Pointer(&iidAudioRenderClient)), uintptr(unsafe.Pointer(&rc))); failed(hr) || rc == 0 {
			return hrError("no render client", hr)
		}
		defer release(rc)
		total := len(pcm) / 2
		pos := 0
		write := func(n int) error {
			if n <= 0 {
				return nil
			}
			var data uintptr
			if hr := call(rc, 3, uintptr(n), uintptr(unsafe.Pointer(&data))); failed(hr) || data == 0 {
				return hrError("the playback buffer cannot be filled", hr)
			}
			copy(unsafe.Slice((*byte)(unsafe.Pointer(data)), 2*n), pcm[2*pos:2*(pos+n)])
			call(rc, 4, uintptr(n), 0)
			pos += n
			res.Frames += int64(n)
			return nil
		}
		if err := write(min(int(bufFrames), total)); err != nil {
			return err
		}
		if hr := call(client, 10); failed(hr) {
			return hrError("the playback did not start", hr)
		}
		defer call(client, 11)
		res.Seconds = float64(total) / float64(rate)
		if started != nil {
			started(res)
		}
		for pos < total {
			time.Sleep(20 * time.Millisecond)
			var pad uint32
			if hr := call(client, 6, uintptr(unsafe.Pointer(&pad))); failed(hr) {
				return hrError("the playback stopped", hr)
			}
			if err := write(min(int(bufFrames-pad), total-pos)); err != nil {
				return err
			}
		}
		for i := 0; i < 200; i++ {
			var pad uint32
			if hr := call(client, 6, uintptr(unsafe.Pointer(&pad))); failed(hr) || pad == 0 {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		return nil
	})
	return res, err
}
