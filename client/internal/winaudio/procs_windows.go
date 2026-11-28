package winaudio

import (
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"holdtotype/internal/listen"
)

type procInfo struct {
	parent uint32
	name   string
	path   string
	start  int64
}

var (
	procMu    sync.Mutex
	procCache = map[uint32]procInfo{}
)

func Processes() (listen.Table, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	t := listen.Table{}
	procMu.Lock()
	defer procMu.Unlock()
	seen := map[uint32]bool{}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		pid, parent := e.ProcessID, e.ParentProcessID
		name := windows.UTF16ToString(e.ExeFile[:])
		seen[pid] = true
		info, ok := procCache[pid]
		if !ok || info.parent != parent || !strings.EqualFold(info.name, name) {
			path, start := processInfo(pid)
			if path == "" {
				path = name
			}
			info = procInfo{parent: parent, name: name, path: path, start: start}
			procCache[pid] = info
		}
		t[pid] = listen.Proc{PID: pid, Parent: parent, Path: info.path, Start: info.start}
	}
	for pid := range procCache {
		if !seen[pid] {
			delete(procCache, pid)
		}
	}
	return t, nil
}

func processInfo(pid uint32) (string, int64) {
	if pid == 0 {
		return "", 0
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", 0
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	path := ""
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &size) == nil {
		path = windows.UTF16ToString(buf[:size])
	}
	var created, exited, kernelTime, userTime windows.Filetime
	var start int64
	if windows.GetProcessTimes(h, &created, &exited, &kernelTime, &userTime) == nil {
		start = created.Nanoseconds()
	}
	return path, start
}

func SystemRoot() string {
	dir, err := windows.GetWindowsDirectory()
	if err != nil {
		return `C:\Windows`
	}
	return dir
}

func Self() uint32 { return windows.GetCurrentProcessId() }
