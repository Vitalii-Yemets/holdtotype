package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	webview "github.com/jchv/go-webview2"

	"holdtotype/internal/evqueue"
	"holdtotype/internal/theme"
)

const (
	gwlStyleBits   = ^uintptr(15)
	gwlExStyleBits = ^uintptr(19)
)

const (
	whCallWndProc  = 4
	wmCreateMsg    = 0x0001
	wmPosChanging  = 0x0046
	swpShowWindow  = 0x0040
	hcbtActivate   = 5
	hcbtSetFocus   = 9
	wsChildStyle   = 0x40000000
	dwmCloak       = 13
	pageCheckWait  = 20 * time.Second
	pageCheckReply = 10 * time.Second
)

var pageChecking *pageCheck

type pageCheck struct {
	data    string
	size    int
	fontPad int

	hook     uintptr
	calls    uintptr
	answered chan struct{}
	reload   func() string

	mu      sync.Mutex
	phase   int
	probed  int
	over    bool
	bytes   int
	units   int
	fonts   int
	jsErr   string
	first   string
	opened  string
	result  string
	shownAs string
}

type pageCheckResult struct {
	Pages  int    `json:"pages"`
	Active string `json:"active"`
	Fonts  []bool `json:"fonts"`
	Faces  int    `json:"faces"`
}

var (
	pageCheckHookOnce sync.Once
	pageCheckHookCB   uintptr
	pageCheckCallCB   uintptr
)

type cwpStruct struct {
	LParam  uintptr
	WParam  uintptr
	Message uint32
	Hwnd    uintptr
}

type windowPos struct {
	Hwnd            uintptr
	HwndInsertAfter uintptr
	X, Y, Cx, Cy    int32
	Flags           uint32
}

func topLevel(hwnd uintptr) bool {
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyleBits)
	return uint32(style)&wsChildStyle == 0
}

func pageCheckCallProc(code, wParam, lParam uintptr) uintptr {
	if int32(code) >= 0 && lParam != 0 {
		m := (*cwpStruct)(unsafe.Pointer(lParam))
		if m.Hwnd != 0 && topLevel(m.Hwnd) {
			switch m.Message {
			case wmCreateMsg:
				ex, _, _ := procGetWindowLongPtrW.Call(m.Hwnd, gwlExStyleBits)
				procSetWindowLongPtrW.Call(m.Hwnd, gwlExStyleBits, ex|wsExToolWindow|wsExNoActivate)
				cloakWindow(m.Hwnd)
			case wmPosChanging:
				if m.LParam != 0 {
					wp := (*windowPos)(unsafe.Pointer(m.LParam))
					wp.Flags = wp.Flags&^swpShowWindow | swpNoActivate
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, code, wParam, lParam)
	return r
}

func cloakWindow(hwnd uintptr) {
	on := int32(1)
	procDwmSetWindowAttribute.Call(hwnd, dwmCloak, uintptr(unsafe.Pointer(&on)), 4)
}

func pageCheckHookProc(code, wParam, lParam uintptr) uintptr {
	switch code {
	case hcbtCreateWnd:
		if lParam != 0 && wParam != 0 {
			if cbt := (*cbtCreateWnd)(unsafe.Pointer(lParam)); cbt.Cs != nil && cbt.Cs.Style&wsChildStyle == 0 {
				cbt.Cs.Style &^= wsVisible
				cbt.Cs.ExStyle |= wsExToolWindow | wsExNoActivate
				cbt.Cs.X, cbt.Cs.Y = offScreenX, offScreenY
				cloakWindow(wParam)
			}
		}
	case hcbtActivate, hcbtSetFocus:
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, code, wParam, lParam)
	return r
}

func (p *pageCheck) hide() func() {
	pageCheckHookOnce.Do(func() {
		pageCheckHookCB = syscall.NewCallback(pageCheckHookProc)
		pageCheckCallCB = syscall.NewCallback(pageCheckCallProc)
	})
	tid, _, _ := procGetCurrentThreadId.Call()
	p.calls, _, _ = procSetWindowsHookExW.Call(whCallWndProc, pageCheckCallCB, 0, tid)
	p.hook, _, _ = procSetWindowsHookExW.Call(whCBT, pageCheckHookCB, 0, tid)
	if p.hook == 0 || p.calls == 0 {
		log.Printf("pagecheck: the hook that keeps the window hidden was not set")
	}
	return func() {}
}

func (p *pageCheck) unhook() {
	for _, h := range []*uintptr{&p.hook, &p.calls} {
		if *h != 0 {
			procUnhookWindowsHookEx.Call(*h)
			*h = 0
		}
	}
}

func (p *pageCheck) fontScript(s string) string {
	if p.fontPad > 0 {
		s += "/*" + strings.Repeat("x", p.fontPad) + "*/"
	}
	p.fonts = len(s)
	return s
}

func (p *pageCheck) jsError(msg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jsErr == "" {
		p.jsErr = msg
	}
}

const pageCheckProbe = `(async()=>{const r={pages:document.querySelectorAll(".page").length,active:(document.querySelector(".page.active")||{}).id||"",fonts:[],faces:0};` +
	`for(const f of ['400 16px "IBM Plex Sans"','600 16px "IBM Plex Sans"','400 16px "IBM Plex Mono"','600 16px "IBM Plex Mono"']){let ok=false;try{const l=await document.fonts.load(f);ok=l.length>0&&document.fonts.check(f)}catch(e){}r.fonts.push(ok)}` +
	`document.fonts.forEach(x=>{if(x.status==="loaded")r.faces++});window.appPageCheck(JSON.stringify(r))})()`

func (p *pageCheck) watch(w webview.WebView, hwnd uintptr, html string) string {
	if p.size > len(html) {
		cut := strings.LastIndex(html, "</body>")
		if cut < 0 {
			cut = len(html)
		}
		fill := p.size - len(html) - len("<!---->")
		if fill < 0 {
			fill = 0
		}
		html = html[:cut] + "<!--" + strings.Repeat("x", fill) + "-->" + html[cut:]
	}
	p.bytes = len(html)
	p.units = len(utf16.Encode([]rune(html)))
	p.answered = make(chan struct{})
	p.probed = -1
	probe := func() {
		p.mu.Lock()
		if p.probed == p.phase || p.over {
			p.mu.Unlock()
			return
		}
		p.probed = p.phase
		p.mu.Unlock()
		w.Dispatch(func() { w.Eval(pageCheckProbe) })
	}
	finish := func() {
		p.mu.Lock()
		if p.over {
			p.mu.Unlock()
			return
		}
		p.over = true
		p.mu.Unlock()
		close(p.answered)
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	_ = w.Bind("appReady", func() {
		go func() {
			time.Sleep(time.Second)
			probe()
		}()
	})
	_ = w.Bind("appPageCheck", func(js string) {
		p.mu.Lock()
		if p.phase == 0 && p.reload != nil {
			p.first = js
			p.phase = 1
			p.mu.Unlock()
			p.shownAs = p.reload()
			w.Dispatch(func() { w.Eval(`appReload("state")`) })
			return
		}
		p.result = js
		p.mu.Unlock()
		finish()
	})
	go func() {
		wait := pageCheckWait
		if p.reload != nil {
			wait *= 2
		}
		select {
		case <-p.answered:
			return
		case <-time.After(wait):
			probe()
		}
		select {
		case <-p.answered:
		case <-time.After(pageCheckReply):
			finish()
		}
	}()
	return html
}

func describePage(js string) (string, bool) {
	var r pageCheckResult
	if js == "" || json.Unmarshal([]byte(js), &r) != nil {
		return "not loaded: no answer from the page", false
	}
	names := []string{"Sans 400", "Sans 600", "Mono 400", "Mono 600"}
	var fonts []string
	all := len(r.Fonts) == len(names)
	for i, n := range names {
		ok := i < len(r.Fonts) && r.Fonts[i]
		all = all && ok
		fonts = append(fonts, fmt.Sprintf("%s %v", n, ok))
	}
	loaded := r.Pages > 0 && r.Active != ""
	return fmt.Sprintf("loaded %v: %d pages, active %q, fonts: %s, %d faces loaded", loaded, r.Pages, r.Active, strings.Join(fonts, ", "), r.Faces), loaded && all
}

func (p *pageCheck) line(lang string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	head := fmt.Sprintf("pagecheck: %s: %d bytes given (%d UTF-16 units), font script %d bytes", lang, p.bytes, p.units, p.fonts)
	jsErr := p.jsErr
	if jsErr == "" {
		jsErr = "none"
	}
	ok := true
	if p.reload != nil {
		first, good := describePage(p.first)
		ok = good
		head += ", opened as " + p.opened + " " + first + ", then switched to " + p.shownAs
	}
	last, good := describePage(p.result)
	return head + " " + last + ", first script error: " + jsErr, ok && good
}

func runPageCheck(args []string) int {
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Printf("pagecheck: config: %v", err)
		return 2
	}
	var langs []string
	size, fontPad, switching := 0, 0, false
	for _, a := range args {
		if a == "switch" {
			switching = true
			continue
		}
		if v, ok := strings.CutPrefix(a, "size="); ok {
			size, _ = strconv.Atoi(v)
			continue
		}
		if v, ok := strings.CutPrefix(a, "fontpad="); ok {
			fontPad, _ = strconv.Atoi(v)
			continue
		}
		if validUILang(a) {
			langs = append(langs, a)
			continue
		}
		log.Printf("pagecheck: %q is not a language, switch, size=<bytes> or fontpad=<bytes>", a)
		return 2
	}
	if len(langs) == 0 {
		langs = uiLangs
	}
	dir, _ := os.Getwd()
	data := filepath.Join(dir, "pagecheck-webview")
	app := &App{cfg: cfg, enabled: true, evq: evqueue.New[ptEvent](8)}
	code := 0
	var lines []string
	skins := theme.SkinIDs()
	for i, l := range langs {
		c := *cfg
		c.UILanguage = l
		if switching {
			c.UILanguage = "en"
			c.Skin = skins[i%len(skins)]
		}
		app.mu.Lock()
		app.cfg = &c
		app.mu.Unlock()
		curLang.Store(c.UILanguage)
		p := &pageCheck{data: data, size: size, fontPad: fontPad}
		if switching {
			next := skins[(i+1)%len(skins)]
			p.opened = "en " + c.Skin
			p.reload = func() string {
				app.mu.Lock()
				n := *app.cfg
				n.UILanguage = l
				n.Skin = next
				app.cfg = &n
				app.mu.Unlock()
				curLang.Store(l)
				return l + " " + next
			}
		}
		pageChecking = p
		settingsOpen.Store(true)
		done := make(chan struct{})
		go func() {
			defer close(done)
			app.settingsThread("state", 1)
		}()
		<-done
		line, ok := p.line(l)
		log.Print(line)
		lines = append(lines, line)
		if !ok {
			code = 1
		}
	}
	pageChecking = nil
	log.Printf("pagecheck: done, exit code %d", code)
	_ = os.WriteFile("pagecheck.txt", []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	return code
}
