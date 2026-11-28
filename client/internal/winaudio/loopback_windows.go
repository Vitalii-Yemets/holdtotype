package winaudio

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	activationProcessLoopback = 1
	loopbackIncludeTree       = 0
	vtBlob                    = 65
	deviceInvalidated         = 0x88890004
	keepSeconds               = 30
	captureBuffer             = 2000000
)

type activationVtbl struct {
	queryInterface uintptr
	addRef         uintptr
	release        uintptr
	completed      uintptr
}

type activation struct {
	vtbl *activationVtbl
	done chan struct{}
	once sync.Once
}

type loopbackParams struct {
	kind uint32
	pid  uint32
	mode uint32
}

type propVariantBlob struct {
	vt   uint16
	r1   uint16
	r2   uint16
	r3   uint16
	size uint32
	pad  uint32
	data uintptr
}

var (
	actOnce sync.Once
	actVtbl activationVtbl
	actLive sync.Map
)

func actQueryInterface(this, riid, out uintptr) uintptr {
	g := *(*windows.GUID)(unsafe.Pointer(riid))
	if g == iidUnknown || g == iidCompletionHandler || g == iidAgileObject {
		*(*uintptr)(unsafe.Pointer(out)) = this
		return sOK
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return eNoInterface
}

func actAddRef(uintptr) uintptr { return 2 }

func actRelease(uintptr) uintptr { return 1 }

func actCompleted(this, _ uintptr) uintptr {
	if v, ok := actLive.Load(this); ok {
		a := v.(*activation)
		a.once.Do(func() { close(a.done) })
	}
	return sOK
}

func activateLoopback(pid uint32) (uintptr, error) {
	if err := procActivateAudioInterface.Find(); err != nil {
		return 0, errors.New("this Windows has no ActivateAudioInterfaceAsync")
	}
	actOnce.Do(func() {
		actVtbl = activationVtbl{
			queryInterface: syscall.NewCallback(actQueryInterface),
			addRef:         syscall.NewCallback(actAddRef),
			release:        syscall.NewCallback(actRelease),
			completed:      syscall.NewCallback(actCompleted),
		}
	})
	params := &loopbackParams{kind: activationProcessLoopback, pid: pid, mode: loopbackIncludeTree}
	pv := &propVariantBlob{vt: vtBlob, size: uint32(unsafe.Sizeof(*params)), data: uintptr(unsafe.Pointer(params))}
	a := &activation{vtbl: &actVtbl, done: make(chan struct{})}
	key := uintptr(unsafe.Pointer(a))
	actLive.Store(key, a)
	defer actLive.Delete(key)
	path, _ := windows.UTF16PtrFromString(`VAD\Process_Loopback`)
	var op uintptr
	hr, _, _ := procActivateAudioInterface.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&iidAudioClient)),
		uintptr(unsafe.Pointer(pv)), key, uintptr(unsafe.Pointer(&op)))
	if failed(hr) || op == 0 {
		runtime.KeepAlive(params)
		runtime.KeepAlive(pv)
		return 0, hrError("process loopback cannot be activated", hr)
	}
	defer release(op)
	select {
	case <-a.done:
	case <-time.After(5 * time.Second):
		runtime.KeepAlive(params)
		runtime.KeepAlive(pv)
		return 0, errors.New("process loopback: Windows did not answer in 5 s")
	}
	runtime.KeepAlive(params)
	runtime.KeepAlive(pv)
	var result int32
	var unk uintptr
	if hr := call(op, 3, uintptr(unsafe.Pointer(&result)), uintptr(unsafe.Pointer(&unk))); failed(hr) {
		return 0, hrError("process loopback result", hr)
	}
	if result < 0 || unk == 0 {
		release(unk)
		return 0, hrError("process loopback is refused", uintptr(uint32(result)))
	}
	return unk, nil
}

type CaptureStats struct {
	Frames  int64
	Packets int64
	Silent  int64
	Dropped int64
}

type ProcCapture struct {
	pid uint32
	max int

	mu  sync.Mutex
	buf []byte

	alive   atomic.Bool
	frames  atomic.Int64
	packets atomic.Int64
	silent  atomic.Int64
	dropped atomic.Int64
	lastErr atomic.Value

	stop     chan struct{}
	stopOnce sync.Once
	done     chan struct{}
}

func OpenProcess(pid uint32, rate int) (*ProcCapture, error) {
	c := &ProcCapture{pid: pid, max: rate * 2 * keepSeconds, stop: make(chan struct{}), done: make(chan struct{})}
	ready := make(chan error, 1)
	go c.run(rate, ready)
	if err := <-ready; err != nil {
		<-c.done
		return nil, err
	}
	return c, nil
}

func (c *ProcCapture) run(rate int, ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(c.done)
	uninit, err := comInit()
	if err != nil {
		ready <- err
		return
	}
	defer uninit()
	client, err := activateLoopback(c.pid)
	if err != nil {
		ready <- err
		return
	}
	defer release(client)
	f := pcmFormat(rate)
	if hr := call(client, 3, shareShared, flagLoopback|flagEventCallback|flagAutoConvertPCM|flagSRCDefault,
		captureBuffer, 0, uintptr(unsafe.Pointer(&f)), 0); failed(hr) {
		ready <- hrError("process loopback: the format is refused", hr)
		return
	}
	event, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		ready <- fmt.Errorf("process loopback: %w", err)
		return
	}
	defer windows.CloseHandle(event)
	if hr := call(client, 13, uintptr(event)); failed(hr) {
		ready <- hrError("process loopback: no event", hr)
		return
	}
	var cc uintptr
	if hr := call(client, 14, uintptr(unsafe.Pointer(&iidAudioCaptureClient)), uintptr(unsafe.Pointer(&cc))); failed(hr) || cc == 0 {
		ready <- hrError("process loopback: no capture client", hr)
		return
	}
	defer release(cc)
	if hr := call(client, 10); failed(hr) {
		ready <- hrError("process loopback did not start", hr)
		return
	}
	c.alive.Store(true)
	ready <- nil
	defer func() {
		call(client, 11)
		c.alive.Store(false)
	}()
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		windows.WaitForSingleObject(event, 100)
		if !c.drain(cc) {
			return
		}
	}
}

func (c *ProcCapture) drain(cc uintptr) bool {
	for {
		var n uint32
		if hr := call(cc, 5, uintptr(unsafe.Pointer(&n))); failed(hr) {
			c.lastErr.Store(hrError("process loopback stopped", hr))
			return false
		}
		if n == 0 {
			return true
		}
		var data uintptr
		var frames, flags uint32
		if hr := call(cc, 3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0); failed(hr) {
			c.lastErr.Store(hrError("process loopback stopped", hr))
			return false
		}
		size := int(frames) * 2
		chunk := make([]byte, size)
		if flags&bufferSilent == 0 && data != 0 && size > 0 {
			copy(chunk, unsafe.Slice((*byte)(unsafe.Pointer(data)), size))
		} else {
			c.silent.Add(1)
		}
		call(cc, 4, uintptr(frames))
		c.packets.Add(1)
		c.frames.Add(int64(frames))
		c.mu.Lock()
		c.buf = append(c.buf, chunk...)
		if over := len(c.buf) - c.max; over > 0 {
			n := copy(c.buf, c.buf[over:])
			c.buf = c.buf[:n]
			c.dropped.Add(int64(over))
		}
		c.mu.Unlock()
	}
}

func (c *ProcCapture) Take() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.buf) == 0 {
		return nil
	}
	out := c.buf
	c.buf = make([]byte, 0, len(out))
	return out
}

func (c *ProcCapture) Alive() bool { return c.alive.Load() }

func (c *ProcCapture) Err() error {
	if v, ok := c.lastErr.Load().(error); ok {
		return v
	}
	return nil
}

func (c *ProcCapture) Stats() CaptureStats {
	return CaptureStats{Frames: c.frames.Load(), Packets: c.packets.Load(), Silent: c.silent.Load(), Dropped: c.dropped.Load()}
}

func (c *ProcCapture) Close() {
	c.stopOnce.Do(func() { close(c.stop) })
	select {
	case <-c.done:
	case <-time.After(3 * time.Second):
	}
}

func Capable() error {
	c, err := OpenProcess(uint32(windows.GetCurrentProcessId()), 16000)
	if err != nil {
		return err
	}
	c.Close()
	return nil
}
