package winaudio

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32                      = windows.NewLazySystemDLL("ole32.dll")
	mmdev                      = windows.NewLazySystemDLL("mmdevapi.dll")
	user32                     = windows.NewLazySystemDLL("user32.dll")
	gdi32                      = windows.NewLazySystemDLL("gdi32.dll")
	kernel                     = windows.NewLazySystemDLL("kernel32.dll")
	procCoCreateInstance       = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree          = ole32.NewProc("CoTaskMemFree")
	procActivateAudioInterface = mmdev.NewProc("ActivateAudioInterfaceAsync")
	procPrivateExtractIcons    = user32.NewProc("PrivateExtractIconsW")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procGetIconInfo            = user32.NewProc("GetIconInfo")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procGetDIBits              = gdi32.NewProc("GetDIBits")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procQueryFullImageName     = kernel.NewProc("QueryFullProcessImageNameW")
)

func guid(d1 uint32, d2, d3 uint16, d4 ...byte) windows.GUID {
	g := windows.GUID{Data1: d1, Data2: d2, Data3: d3}
	copy(g.Data4[:], d4)
	return g
}

var (
	iidUnknown            = guid(0x00000000, 0x0000, 0x0000, 0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46)
	iidAgileObject        = guid(0x94ea2b94, 0xe9cc, 0x49e0, 0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90)
	iidCompletionHandler  = guid(0x41D949AB, 0x9862, 0x444A, 0x80, 0xF6, 0xC2, 0x61, 0x33, 0x4D, 0xA5, 0xEB)
	iidAudioClient        = guid(0x1CB9AD4C, 0xDBFA, 0x4c32, 0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2)
	iidAudioCaptureClient = guid(0xC8ADBD64, 0xE71E, 0x48a0, 0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17)
	iidAudioRenderClient  = guid(0xF294ACFC, 0x3146, 0x4483, 0xA7, 0xBF, 0xAD, 0xDC, 0xA7, 0xC2, 0x60, 0xE2)
	iidSimpleVolume       = guid(0x87CE5498, 0x68D6, 0x44E5, 0x92, 0x15, 0x6D, 0xA4, 0x7E, 0xF8, 0x83, 0xD8)
	clsidDeviceEnumerator = guid(0xBCDE0395, 0xE52F, 0x467C, 0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E)
	iidDeviceEnumerator   = guid(0xA95664D2, 0x9614, 0x4F35, 0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6)
	iidSessionManager2    = guid(0x77AA99A0, 0x1BD6, 0x484F, 0x8B, 0xC7, 0x2C, 0x65, 0x4C, 0x9A, 0x9B, 0x6F)
	iidSessionControl2    = guid(0xbfb7ff88, 0x7239, 0x4fc9, 0x8f, 0xa2, 0x07, 0xc9, 0x50, 0xbe, 0x9c, 0x6d)
	iidMeterInformation   = guid(0xC02216F6, 0x8C67, 0x4B5B, 0x9D, 0x00, 0xD0, 0x08, 0xE7, 0x3E, 0x00, 0x64)
)

const (
	sOK          = 0
	eNoInterface = 0x80004002
	clsctxAll    = 23

	shareShared        = 0
	flagLoopback       = 0x00020000
	flagEventCallback  = 0x00040000
	flagAutoConvertPCM = 0x80000000
	flagSRCDefault     = 0x08000000
	bufferSilent       = 0x2
	sessionHide        = 0x20000000

	eRender      = 0
	deviceActive = 1
	sessionGone  = 2
	sessionOn    = 1
)

func call(obj uintptr, index int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(index)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func release(obj uintptr) {
	if obj != 0 {
		call(obj, 2)
	}
}

func failed(hr uintptr) bool { return int32(hr) < 0 }

func hrError(what string, hr uintptr) error {
	return fmt.Errorf("%s: 0x%08x", what, uint32(hr))
}

func queryInterface(obj uintptr, iid *windows.GUID) (uintptr, error) {
	var out uintptr
	if hr := call(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))); failed(hr) || out == 0 {
		return 0, hrError("QueryInterface", hr)
	}
	return out, nil
}

type waveFormat struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	Size           uint16
}

func pcmFormat(rate int) waveFormat {
	return waveFormat{FormatTag: 1, Channels: 1, SamplesPerSec: uint32(rate), AvgBytesPerSec: uint32(rate * 2), BlockAlign: 2, BitsPerSample: 16}
}

func comInit() (func(), error) {
	err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED)
	if err == nil {
		return windows.CoUninitialize, nil
	}
	if en, ok := err.(syscall.Errno); ok {
		switch uint32(en) {
		case 1:
			return windows.CoUninitialize, nil
		case 0x80010106:
			return func() {}, nil
		}
	}
	return func() {}, fmt.Errorf("COM: %w", err)
}

func newEnumerator() (uintptr, error) {
	var en uintptr
	hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidDeviceEnumerator)), uintptr(unsafe.Pointer(&en)))
	if failed(hr) || en == 0 {
		return 0, hrError("the device list cannot be read", hr)
	}
	return en, nil
}
