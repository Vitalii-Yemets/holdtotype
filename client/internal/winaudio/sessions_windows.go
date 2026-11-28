package winaudio

import (
	"runtime"
	"unsafe"

	"holdtotype/internal/listen"
)

func withCOM(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	uninit, err := comInit()
	if err != nil {
		return err
	}
	defer uninit()
	return fn()
}

func Sessions() ([]listen.Session, error) {
	var out []listen.Session
	err := withCOM(func() error {
		en, err := newEnumerator()
		if err != nil {
			return err
		}
		defer release(en)
		var col uintptr
		if hr := call(en, 3, eRender, deviceActive, uintptr(unsafe.Pointer(&col))); failed(hr) || col == 0 {
			return hrError("the playback devices cannot be listed", hr)
		}
		defer release(col)
		var n uint32
		call(col, 3, uintptr(unsafe.Pointer(&n)))
		for i := uint32(0); i < n; i++ {
			var dev uintptr
			if hr := call(col, 4, uintptr(i), uintptr(unsafe.Pointer(&dev))); failed(hr) || dev == 0 {
				continue
			}
			out = append(out, deviceSessions(dev)...)
			release(dev)
		}
		return nil
	})
	return out, err
}

func deviceSessions(dev uintptr) []listen.Session {
	var mgr uintptr
	if hr := call(dev, 3, uintptr(unsafe.Pointer(&iidSessionManager2)), clsctxAll, 0, uintptr(unsafe.Pointer(&mgr))); failed(hr) || mgr == 0 {
		return nil
	}
	defer release(mgr)
	var se uintptr
	if hr := call(mgr, 5, uintptr(unsafe.Pointer(&se))); failed(hr) || se == 0 {
		return nil
	}
	defer release(se)
	var n int32
	call(se, 3, uintptr(unsafe.Pointer(&n)))
	var out []listen.Session
	for j := int32(0); j < n; j++ {
		var ctl uintptr
		if hr := call(se, 4, uintptr(j), uintptr(unsafe.Pointer(&ctl))); failed(hr) || ctl == 0 {
			continue
		}
		if s, ok := describeSession(ctl); ok {
			out = append(out, s)
		}
		release(ctl)
	}
	return out
}

func describeSession(ctl uintptr) (listen.Session, bool) {
	c2, err := queryInterface(ctl, &iidSessionControl2)
	if err != nil {
		return listen.Session{}, false
	}
	defer release(c2)
	var state int32
	call(c2, 3, uintptr(unsafe.Pointer(&state)))
	if state == sessionGone {
		return listen.Session{}, false
	}
	var pid uint32
	if hr := call(c2, 14, uintptr(unsafe.Pointer(&pid))); failed(hr) || pid == 0 {
		return listen.Session{}, false
	}
	s := listen.Session{PID: pid, Active: state == sessionOn}
	if meter, err := queryInterface(ctl, &iidMeterInformation); err == nil {
		var peak float32
		if hr := call(meter, 3, uintptr(unsafe.Pointer(&peak))); !failed(hr) {
			s.Peak = peak
		}
		release(meter)
	}
	return s, true
}
