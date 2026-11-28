package winaudio

import (
	"runtime"
	"sync"
	"time"
	"unsafe"

	"holdtotype/internal/listen"
)

const (
	meterRefresh = 2 * time.Second
	meterIdle    = 30 * time.Second
)

type heldSession struct {
	ctl2  uintptr
	meter uintptr
	pid   uint32
}

type meterReq struct {
	reply chan meterReply
}

type meterReply struct {
	sessions []listen.Session
	err      error
}

var (
	meterMu sync.Mutex
	meterCh chan meterReq
)

func Levels() ([]listen.Session, error) {
	meterMu.Lock()
	if meterCh == nil {
		meterCh = make(chan meterReq)
		go meterWorker(meterCh)
	}
	ch := meterCh
	meterMu.Unlock()
	req := meterReq{reply: make(chan meterReply, 1)}
	ch <- req
	r := <-req.reply
	return r.sessions, r.err
}

func meterWorker(ch chan meterReq) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	uninit, err := comInit()
	var held []heldSession
	var at time.Time
	drop := func() {
		for _, h := range held {
			release(h.meter)
			release(h.ctl2)
		}
		held = nil
	}
	defer func() {
		drop()
		uninit()
	}()
	idle := time.NewTimer(meterIdle)
	defer idle.Stop()
	for {
		select {
		case req := <-ch:
			if !idle.Stop() {
				<-idle.C
			}
			idle.Reset(meterIdle)
			if err != nil {
				req.reply <- meterReply{err: err}
				continue
			}
			if held == nil || time.Since(at) > meterRefresh {
				drop()
				held, err = holdSessions()
				at = time.Now()
				if err != nil {
					req.reply <- meterReply{err: err}
					err = nil
					continue
				}
			}
			req.reply <- meterReply{sessions: readHeld(held)}
		case <-idle.C:
			drop()
			idle.Reset(meterIdle)
		}
	}
}

func holdSessions() ([]heldSession, error) {
	en, err := newEnumerator()
	if err != nil {
		return nil, err
	}
	defer release(en)
	var col uintptr
	if hr := call(en, 3, eRender, deviceActive, uintptr(unsafe.Pointer(&col))); failed(hr) || col == 0 {
		return nil, hrError("the playback devices cannot be listed", hr)
	}
	defer release(col)
	var n uint32
	call(col, 3, uintptr(unsafe.Pointer(&n)))
	var out []heldSession
	for i := uint32(0); i < n; i++ {
		var dev uintptr
		if hr := call(col, 4, uintptr(i), uintptr(unsafe.Pointer(&dev))); failed(hr) || dev == 0 {
			continue
		}
		out = append(out, holdDevice(dev)...)
		release(dev)
	}
	return out, nil
}

func holdDevice(dev uintptr) []heldSession {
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
	var out []heldSession
	for j := int32(0); j < n; j++ {
		var ctl uintptr
		if hr := call(se, 4, uintptr(j), uintptr(unsafe.Pointer(&ctl))); failed(hr) || ctl == 0 {
			continue
		}
		c2, err := queryInterface(ctl, &iidSessionControl2)
		if err != nil {
			release(ctl)
			continue
		}
		var pid uint32
		if hr := call(c2, 14, uintptr(unsafe.Pointer(&pid))); failed(hr) || pid == 0 {
			release(c2)
			release(ctl)
			continue
		}
		meter, _ := queryInterface(ctl, &iidMeterInformation)
		release(ctl)
		out = append(out, heldSession{ctl2: c2, meter: meter, pid: pid})
	}
	return out
}

func readHeld(held []heldSession) []listen.Session {
	out := make([]listen.Session, 0, len(held))
	for _, h := range held {
		var state int32
		call(h.ctl2, 3, uintptr(unsafe.Pointer(&state)))
		if state == sessionGone {
			continue
		}
		s := listen.Session{PID: h.pid, Active: state == sessionOn}
		if h.meter != 0 {
			var peak float32
			if hr := call(h.meter, 3, uintptr(unsafe.Pointer(&peak))); !failed(hr) {
				s.Peak = peak
			}
		}
		out = append(out, s)
	}
	return out
}
