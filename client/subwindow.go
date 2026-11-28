package main

import (
	"fmt"
	"log"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"holdtotype/internal/appid"
	"holdtotype/internal/ovplace"
	"holdtotype/internal/subtitles"
	"holdtotype/internal/subwin"
)

const (
	subPhaseLoading = iota
	subPhaseListening
	subPhaseRestarting
	subPhaseWaiting
	subPhaseApps
)

const (
	wmSwSet         = 0x0400 + 20
	wmSwLayout      = 0x0400 + 21
	wmMouseActivate = 0x0021
	wmMouseWheel    = 0x020A
	wmCaptureLost   = 0x0215
	wmPrintClient   = 0x0318
	maNoActivate    = 3

	swTimerID   = 1
	swMinW      = 520
	swMaxW      = 1100
	swShare     = 56
	swBottomGap = 150
	swSideGap   = 24
	swGripDIP   = 6
	swColMinDIP = 120
	swWheelRows = 3
	swFastTick  = 50
	swSlowTick  = 100
	swKeepRunes = 1 << 20
)

var swSizes = map[string]int32{"s": 15, "m": 19, "l": 25}

type swLook struct {
	header    int32
	dotX      int32
	dotR      int32
	dotRest   float64
	halo      int32
	textX     int32
	closeL    int32
	closeR    int32
	lineX     int32
	padX      int32
	padTop    int32
	padBottom int32
	alpha     uintptr
	glowTitle bool
}

var (
	swPlateLook = swLook{header: ovH, dotX: ovDotX, dotR: ovDotR, dotRest: ovDotRest, halo: ovDotHalo, textX: ovTextX,
		closeL: ovCloseL, closeR: ovCloseR, lineX: ovLineX, padX: ovPadX, padTop: ovPadY, padBottom: ovPadY, alpha: ovAlpha, glowTitle: true}
	swTerminalLook = swLook{header: 30, dotX: 18, dotR: 4, dotRest: 1, halo: 4, textX: 32,
		closeL: 40, closeR: 6, lineX: 10, padX: 16, padTop: 4, padBottom: 12, alpha: 235}
)

func swLookNow() swLook {
	if skinID() == "terminal" {
		return swTerminalLook
	}
	return swPlateLook
}

var procGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")

type subWindowSource interface {
	windowPhase() int
	windowHeader() (bool, string, string)
	windowLines() []subtitles.Row
	windowPieces() ([]subtitles.PieceView, bool)
}

const (
	partHeard = iota
	partTranslation
)

type swLine struct {
	text string
	kind int
	ref  subwin.LineRef
}

type subPart struct {
	kind     int
	src      subWindowSource
	reveal   *subtitles.Revealer
	scroll   subwin.Scroll
	area     rect
	dim      bool
	lastRows []subtitles.Row
	busy     bool
	refs     []subwin.LineRef
	visible  int
	wheel    int
}

func newSubPart(kind int, src subWindowSource) *subPart {
	p := &subPart{kind: kind, src: src}
	if kind == partTranslation {
		p.reveal = subtitles.NewRevealer()
	}
	return p
}

func (p *subPart) fetch() []subtitles.Row {
	if p.src == nil {
		return nil
	}
	if p.kind == partTranslation {
		views, hearing := p.src.windowPieces()
		rows, busy := p.reveal.Rows(views, hearing, time.Now())
		p.busy = busy
		return rows
	}
	p.busy = false
	return p.src.windowLines()
}

func (p *subPart) contains(y int32) bool {
	return y >= p.area.Top && y < p.area.Bottom
}

var (
	swWrapMu    sync.Mutex
	swWrapCache = map[string][]string{}
)

func swWrap(hdc, font uintptr, text string, width int32) []string {
	key := fmt.Sprintf("%d/%d/%s", font, width, text)
	swWrapMu.Lock()
	if lines, ok := swWrapCache[key]; ok {
		swWrapMu.Unlock()
		return lines
	}
	swWrapMu.Unlock()
	lines := subwin.Wrap(text, width, func(s string) int32 {
		u, _ := windows.UTF16FromString(s)
		var size struct{ cx, cy int32 }
		procGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&size)))
		return size.cx
	})
	swWrapMu.Lock()
	if len(swWrapCache) > 4000 {
		swWrapCache = map[string][]string{}
	}
	swWrapCache[key] = lines
	swWrapMu.Unlock()
	return lines
}

type swHeader struct {
	title string
	codes string
}

func (h swHeader) key() string { return h.title + "\x00" + h.codes }

type subWindow struct {
	class string
	once  sync.Once
	ready chan struct{}

	mu      sync.Mutex
	hwnd    uintptr
	src     subWindowSource
	rows    int32
	size    string
	pos     string
	monitor string
	custom  map[string]ovplace.Frac
	box     map[string]subwin.Box
	trOnly  bool
	arrange string
	onClose func()
	onMoved func(key string, f ovplace.Frac)
	onSized func(key string, b subwin.Box)

	shown     bool
	hover     bool
	dragging  bool
	dragMoved bool
	dragDX    int32
	dragDY    int32
	resizing  bool
	resEdges  int
	resStart  ovplace.Rect
	resPt     point
	resRows   int32
	x, y      int32
	w, h      int32
	lineH     int32
	dpi       int32
	parts     []*subPart
	partsTr   bool
	top       int32
	splitY    int32
	splitting bool
	columns   bool
	col       int32
	colX      int32
	colMoving bool
	followAt  rect
	tick      int
	lastPhase int
	lastHead  string
	lastPaint time.Time
	ticks     int
	buf       backBuf
}

func newSubWindow(class string) *subWindow {
	return &subWindow{
		class:     class,
		ready:     make(chan struct{}),
		rows:      defaultSubtitlesLines,
		size:      "m",
		pos:       ovPosBottom,
		arrange:   subwin.LayoutRows,
		dpi:       96,
		lastPhase: -1,
	}
}

var (
	swMain     = newSubWindow("SubtitlesWnd")
	swByHwnd   sync.Map
	swProcOnce sync.Once
	swProc     uintptr

	swFontMu sync.Mutex
	swFonts  = map[string]uintptr{}
)

func subWindowConfigure(cfg *Config) {
	swMain.configure(cfg)
}

func subWindowShow(src subWindowSource, onClose func(), onMoved func(string, ovplace.Frac), onSized func(string, subwin.Box)) {
	swMain.show(src, onClose, onMoved, onSized)
}

func subWindowRestyle() {
	swMain.mu.Lock()
	hwnd := swMain.hwnd
	swMain.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmSwLayout, 0, 0)
	}
}

func subWindowHide(src subWindowSource) {
	swMain.hide(src)
}

func (sw *subWindow) configure(cfg *Config) {
	rows := cfg.SubtitlesLines
	if rows < minSubtitlesLines || rows > maxSubtitlesLines {
		rows = defaultSubtitlesLines
	}
	size := cfg.SubtitlesSize
	if !validSubtitlesSize(size) {
		size = "m"
	}
	pos := cfg.SubtitlesPos
	if !subwin.ValidPosition(pos) {
		pos = ovPosBottom
	}
	mon := cfg.SubtitlesMonitor
	if !validOverlayMonitor(mon) {
		mon = ""
	}
	places := map[string]ovplace.Frac{}
	for k, v := range cfg.SubtitlesXY {
		places[k] = v
	}
	boxes := map[string]subwin.Box{}
	for k, v := range cfg.SubtitlesBox {
		boxes[k] = v
	}
	sw.mu.Lock()
	sw.rows = int32(rows)
	sw.size = size
	sw.pos = pos
	sw.monitor = mon
	sw.custom = places
	sw.box = boxes
	sw.trOnly = cfg.SubtitlesTranslationOnly
	sw.arrange = subwin.Layout(cfg.SubtitlesLayout)
	hwnd := sw.hwnd
	sw.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmSwLayout, 0, 0)
	}
}

func (sw *subWindow) show(src subWindowSource, onClose func(), onMoved func(string, ovplace.Frac), onSized func(string, subwin.Box)) {
	sw.once.Do(sw.startThread)
	<-sw.ready
	sw.mu.Lock()
	sw.src = src
	sw.onClose = onClose
	sw.onMoved = onMoved
	sw.onSized = onSized
	hwnd := sw.hwnd
	sw.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmSwSet, 0, 0)
	}
}

func (sw *subWindow) hide(src subWindowSource) {
	sw.mu.Lock()
	if sw.src != src {
		sw.mu.Unlock()
		return
	}
	had := sw.src != nil
	sw.src = nil
	sw.onClose = nil
	sw.onMoved = nil
	sw.onSized = nil
	hwnd := sw.hwnd
	sw.mu.Unlock()
	if had && hwnd != 0 {
		procPostMessageW.Call(hwnd, wmSwSet, 0, 0)
	}
}

func subWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if v, ok := swByHwnd.Load(hwnd); ok {
		return v.(*subWindow).proc(hwnd, msg, wParam, lParam)
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func (sw *subWindow) startThread() {
	swProcOnce.Do(func() { swProc = syscall.NewCallback(subWndProc) })
	go func() {
		runtime.LockOSThread()
		className, _ := windows.UTF16PtrFromString(appid.Class(sw.class))
		wc := wndClassExW{
			Size:      uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:   swProc,
			ClassName: className,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExLayered|wsExToolWindow|wsExNoActivate|0x00000008,
			uintptr(unsafe.Pointer(className)), 0,
			wsPopup,
			0, 0, 600, 140,
			0, 0, 0, 0,
		)
		if hwnd != 0 {
			swByHwnd.Store(hwnd, sw)
			applyDarkCaption(hwnd)
			procSetLayeredWindowAttributes.Call(hwnd, 0, swLookNow().alpha, lwaAlpha)
		} else {
			log.Printf("subtitles: the window was not created")
		}
		sw.mu.Lock()
		sw.hwnd = hwnd
		sw.mu.Unlock()
		close(sw.ready)
		if hwnd == 0 {
			return
		}
		var m msgStruct
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
}

func swFont(face string, weight int32, px int32) uintptr {
	key := fmt.Sprintf("%s/%d/%d", face, weight, px)
	swFontMu.Lock()
	defer swFontMu.Unlock()
	if f, ok := swFonts[key]; ok {
		return f
	}
	name, _ := windows.UTF16PtrFromString(face)
	f, _, _ := procCreateFontW.Call(uintptr(^uintptr(px)+1), 0, 0, 0, uintptr(weight),
		0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(name)))
	swFonts[key] = f
	return f
}

func (sw *subWindow) textFont(dpi int32) uintptr {
	sw.mu.Lock()
	size := sw.size
	sw.mu.Unlock()
	skin := themeLook()
	return swFont(skin.FontGDI, skin.Weight, scaleDPI(swSizes[size], dpi))
}

func swMeasureLine(font uintptr) int32 {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return 0
	}
	defer procReleaseDC.Call(0, hdc)
	old, _, _ := procSelectObject.Call(hdc, font)
	defer procSelectObject.Call(hdc, old)
	probe, _ := windows.UTF16FromString("Ag")
	r := rect{}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&probe[0])), uintptr(len(probe)-1),
		uintptr(unsafe.Pointer(&r)), 0x0400|0x0020)
	return r.Bottom - r.Top
}

func (sw *subWindow) place() (work, screen rect) {
	sw.mu.Lock()
	pick := sw.monitor
	sw.mu.Unlock()
	if pick != "" && pick != "cursor" {
		idx, err := strconv.Atoi(pick)
		mons := listMonitors()
		if err == nil && idx >= 0 && idx < len(mons) {
			return mons[idx].Work, mons[idx].Screen
		}
	}
	if sw.shown && sw.w > 0 {
		return monitorRectsForPoint(sw.x+sw.w/2, sw.y+sw.h/2)
	}
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return monitorRectsForPoint(pt.X, pt.Y)
}

func (sw *subWindow) limits(wa rect, dpi, lineH int32) subwin.Limits {
	px := func(v int32) int32 { return scaleDPI(v, dpi) }
	look := swLookNow()
	chrome := px(look.header) + px(look.padTop) + px(look.padBottom)
	minRows := subwin.MinRows(len(sw.parts), sw.columns)
	return subwin.NewLimits(px(subwin.BoxMinW), wa.Right-wa.Left, wa.Bottom-wa.Top, chrome, lineH, minRows)
}

func (sw *subWindow) measure(wa, screen rect, dpi int32) (w, h, lineH int32) {
	px := func(v int32) int32 { return scaleDPI(v, dpi) }
	waW := wa.Right - wa.Left
	w = waW * swShare / 100
	if w < px(swMinW) {
		w = px(swMinW)
	}
	if w > px(swMaxW) {
		w = px(swMaxW)
	}
	lineH = swMeasureLine(sw.textFont(dpi))
	if lineH <= 0 {
		lineH = px(24)
	}
	sw.mu.Lock()
	rows := sw.rows
	b, sized := sw.box[ovplace.ResKey(toPlace(screen))]
	sw.mu.Unlock()
	rows, sw.top = subwin.DefaultRows(rows, int32(len(sw.parts)))
	sw.col = 0
	if sized {
		w, rows = px(b.W), b.Rows
		sw.top = b.Top
		sw.col = b.Col
	}
	l := sw.limits(wa, dpi, lineH)
	return l.Width(w), l.Height(rows), lineH
}

func (sw *subWindow) setParts() {
	sw.mu.Lock()
	src := sw.src
	sw.mu.Unlock()
	if src == nil {
		sw.parts = nil
		return
	}
	translated, _, _ := src.windowHeader()
	sw.mu.Lock()
	only := sw.trOnly
	layout := sw.arrange
	sw.mu.Unlock()
	sw.partsTr = translated
	var kinds []int
	heard, translation := subwin.Parts(translated, only)
	if heard {
		kinds = append(kinds, partHeard)
	}
	if translation {
		kinds = append(kinds, partTranslation)
	}
	same := len(kinds) == len(sw.parts)
	for i := 0; same && i < len(kinds); i++ {
		same = sw.parts[i].kind == kinds[i] && sw.parts[i].src == src
	}
	if !same {
		had := make([]int, len(sw.parts))
		for i, p := range sw.parts {
			had[i] = -1
			if p.src == src {
				had[i] = p.kind
			}
		}
		parts := make([]*subPart, len(kinds))
		for i, j := range subwin.Reuse(had, kinds) {
			if j >= 0 {
				parts[i] = sw.parts[j]
			} else {
				parts[i] = newSubPart(kinds[i], src)
			}
		}
		sw.parts = parts
	}
	for _, p := range sw.parts {
		p.dim = p.kind == partHeard && len(sw.parts) > 1
	}
	sw.columns = subwin.InColumns(layout, len(sw.parts))
	sw.layoutParts()
}

func (sw *subWindow) layoutParts() {
	area := sw.textArea()
	sw.splitY = 0
	sw.colX = 0
	if len(sw.parts) == 2 && sw.columns {
		px := func(v int32) int32 { return scaleDPI(v, sw.dpi) }
		left, right, x := subwin.ColAreas(sw.w, area.Top, area.Bottom, px(swLookNow().padX), px(swColMinDIP), sw.col)
		sw.colX = x
		sw.parts[0].area = rect{Left: left.Left, Top: left.Top, Right: left.Right, Bottom: left.Bottom}
		sw.parts[1].area = rect{Left: right.Left, Top: right.Top, Right: right.Right, Bottom: right.Bottom}
		return
	}
	if len(sw.parts) == 2 && sw.lineH > 0 {
		upper, _ := subwin.SplitRows((area.Bottom-area.Top)/sw.lineH, sw.top)
		sw.splitY = area.Top + upper*sw.lineH
		up, low := area, area
		up.Bottom = sw.splitY
		low.Top = sw.splitY
		sw.parts[0].area = up
		sw.parts[1].area = low
		return
	}
	for _, p := range sw.parts {
		p.area = area
	}
}

func (sw *subWindow) textArea() rect {
	px := func(v int32) int32 { return scaleDPI(v, sw.dpi) }
	look := swLookNow()
	return rect{Left: px(look.padX), Top: px(look.header) + px(look.padTop), Right: sw.w - px(look.padX), Bottom: sw.h - px(look.padBottom)}
}

func (sw *subWindow) totalRows() int32 {
	a := sw.textArea()
	if sw.lineH <= 0 {
		return 0
	}
	return (a.Bottom - a.Top) / sw.lineH
}

func (sw *subWindow) onSplit(y int32) bool {
	return len(sw.parts) == 2 && sw.splitY > 0 && subwin.HitSplit(y, sw.splitY, scaleDPI(swGripDIP, sw.dpi))
}

func (sw *subWindow) colLine() (int32, int32) {
	px := func(v int32) int32 { return scaleDPI(v, sw.dpi) }
	look := swLookNow()
	return px(look.header), sw.h - px(look.lineX)
}

func (sw *subWindow) onColumn(x, y int32) bool {
	if !sw.columns || sw.colX <= 0 || len(sw.parts) != 2 {
		return false
	}
	top, bottom := sw.colLine()
	return subwin.HitColumn(x, y, sw.colX, top, bottom, scaleDPI(swGripDIP, sw.dpi))
}

func (sw *subWindow) columnTo(hwnd uintptr, x int32) {
	px := func(v int32) int32 { return scaleDPI(v, sw.dpi) }
	col := subwin.ColAt(x, sw.w, px(swLookNow().padX), px(swColMinDIP))
	if col == sw.col {
		return
	}
	sw.col = col
	sw.layoutParts()
	sw.renderNow(hwnd)
}

func (sw *subWindow) splitTo(hwnd uintptr, y int32) {
	rows := subwin.SplitAt(y, sw.textArea().Top, sw.lineH, sw.totalRows())
	if rows == 0 || rows == sw.top {
		return
	}
	sw.top = rows
	sw.layoutParts()
	sw.renderNow(hwnd)
}

func (sw *subWindow) saveBox() {
	_, screen := monitorRectsForPoint(sw.x+sw.w/2, sw.y+sw.h/2)
	key := ovplace.ResKey(toPlace(screen))
	rows := sw.totalRows()
	if sw.resizing {
		rows = sw.resRows
	}
	top := sw.top
	if len(sw.parts) == 2 && !sw.columns {
		top, _ = subwin.SplitRows(rows, sw.top)
	}
	b := subwin.Box{W: sw.w * 96 / sw.dpi, Rows: rows, Top: top}
	if subwin.ValidCol(sw.col) {
		b.Col = sw.col
	}
	if b.W < subwin.BoxMinW {
		b.W = subwin.BoxMinW
	}
	if b.Top >= b.Rows {
		b.Top = 0
	}
	sw.mu.Lock()
	if sw.box == nil {
		sw.box = map[string]subwin.Box{}
	}
	sw.box[key] = b
	cb := sw.onSized
	sw.mu.Unlock()
	log.Printf("subtitles: the window size %d dip, %d rows, %d above the line, the column border at %d of 1000 is kept for the %s screen", b.W, b.Rows, b.Top, b.Col, key)
	if cb != nil {
		go cb(key, b)
	}
}

func (sw *subWindow) setRect(hwnd uintptr, x, y, w, h, lineH, dpi int32) {
	sw.x, sw.y, sw.w, sw.h, sw.lineH, sw.dpi = x, y, w, h, lineH, dpi
	sw.layoutParts()
	procSetWindowPos.Call(hwnd, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
	procSetWindowRgn.Call(hwnd, swRegion(w, h, dpi), 1)
}

func (sw *subWindow) layout(hwnd uintptr) {
	wa, screen := sw.place()
	dpi := dpiForPoint(wa.Left+(wa.Right-wa.Left)/2, wa.Top+(wa.Bottom-wa.Top)/2)
	w, h, lineH := sw.measure(wa, screen, dpi)
	sw.mu.Lock()
	custom, pos := sw.custom, sw.pos
	sw.mu.Unlock()
	var x, y int32
	if f, ok := custom[ovplace.ResKey(toPlace(screen))]; ok && pos == ovPosCustom {
		x, y = ovplace.Custom(f, toPlace(wa), w, h)
	} else {
		x, y = subwin.Place(pos, toPlace(wa), w, h, scaleDPI(swSideGap, dpi), scaleDPI(swBottomGap, dpi))
	}
	sw.setRect(hwnd, x, y, w, h, lineH, dpi)
}

func (sw *subWindow) rescale(hwnd uintptr) bool {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	cx, cy := pt.X, pt.Y
	if !sw.dragging {
		cx, cy = sw.x+sw.w/2, sw.y+sw.h/2
	}
	dpi := dpiForPoint(cx, cy)
	if dpi == sw.dpi || sw.w <= 0 || sw.h <= 0 {
		return false
	}
	wa, screen := monitorRectsForPoint(cx, cy)
	w, h, lineH := sw.measure(wa, screen, dpi)
	var x, y int32
	if sw.dragging {
		sw.dragDX = int32(int64(sw.dragDX) * int64(w) / int64(sw.w))
		sw.dragDY = int32(int64(sw.dragDY) * int64(h) / int64(sw.h))
		x, y = pt.X-sw.dragDX, pt.Y-sw.dragDY
	} else {
		x, y = cx-w/2, cy-h/2
	}
	log.Printf("subtitles: the window is on a screen at %d DPI now, %dx%d", dpi, w, h)
	sw.setRect(hwnd, x, y, w, h, lineH, dpi)
	sw.renderNow(hwnd)
	return true
}

func swRegion(w, h, dpi int32) uintptr {
	if !themeRoundCorners() || w <= 0 || h <= 0 {
		return 0
	}
	r := scaleDPI(themeLook().Radius, dpi)
	if r < 2 {
		r = 2
	}
	if max := h / 2; r > max {
		r = max
	}
	rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(2*r), uintptr(2*r))
	return rgn
}

func (sw *subWindow) inClose(x, y int32) bool {
	px := func(v int32) int32 { return scaleDPI(v, sw.dpi) }
	look := swLookNow()
	return x >= sw.w-px(look.closeL) && x < sw.w && y >= 0 && y < px(look.header)
}

func swCursorClient(hwnd uintptr) (int32, int32) {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func (sw *subWindow) content() (int, swHeader, bool) {
	sw.mu.Lock()
	src := sw.src
	sw.mu.Unlock()
	if src == nil {
		return 0, swHeader{}, false
	}
	translated, lang, to := src.windowHeader()
	head := swHeader{title: tr(subwin.TitleKey(translated)), codes: subwin.Codes(lang, to, translated)}
	return src.windowPhase(), head, true
}

func (sw *subWindow) applyState(hwnd uintptr) {
	_, _, on := sw.content()
	if !on {
		if sw.dragging {
			procReleaseCapture.Call()
			sw.dragging = false
		}
		procKillTimer.Call(hwnd, swTimerID)
		procShowWindow.Call(hwnd, swHide)
		sw.shown = false
		sw.parts = nil
		sw.followAt = rect{}
		sw.lastPhase, sw.lastHead = -1, ""
		return
	}
	sw.setParts()
	if !sw.shown {
		sw.layout(hwnd)
	}
	sw.shown = true
	sw.tick = swSlowTick
	procSetTimer.Call(hwnd, swTimerID, uintptr(sw.tick), 0)
	procShowWindow.Call(hwnd, swShowNoActivate)
	overlayRaise(hwnd)
	sw.renderNow(hwnd)
}

func (sw *subWindow) renderNow(hwnd uintptr) {
	hdc, _, _ := procGetDC.Call(hwnd)
	if hdc == 0 {
		return
	}
	sw.frame(hwnd, hdc)
	procReleaseDC.Call(hwnd, hdc)
}

func (sw *subWindow) frame(hwnd, hdc uintptr) {
	var rc rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	mem := sw.buf.begin(hdc, rc.Right-rc.Left, rc.Bottom-rc.Top)
	if mem == 0 {
		sw.render(hwnd, hdc)
		return
	}
	sw.render(hwnd, mem)
	sw.buf.blit(hdc)
	sw.lastPaint = time.Now()
}

func swPhaseText(phase int) string {
	switch phase {
	case subPhaseLoading:
		return tr("sub.loading")
	case subPhaseRestarting:
		return tr("sub.restarting")
	case subPhaseWaiting:
		return tr("sub.waiting")
	case subPhaseApps:
		return tr("sub.listening.apps")
	}
	return tr("sub.listening")
}

func (sw *subWindow) render(hwnd, hdc uintptr) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("subtitles window: panic: %v", r)
		}
	}()
	var rc rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	dpi := sw.dpi
	px := func(v int32) int32 { return scaleDPI(v, dpi) }
	phase, hdr, _ := sw.content()
	sw.lastPhase, sw.lastHead = phase, hdr.key()
	partRows := make([][]subtitles.Row, len(sw.parts))
	hasText := false
	back := false
	for i, p := range sw.parts {
		partRows[i] = p.fetch()
		p.lastRows = partRows[i]
		if swHasText(partRows[i]) {
			hasText = true
		}
		if p.scroll.Back() {
			back = true
		}
	}

	fill := func(r rect, color uintptr) {
		br, _, _ := procCreateSolidBrush.Call(color)
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), br)
		procDeleteObject.Call(br)
	}
	draw := func(s string, r rect, color uintptr, flags uintptr) rect {
		u, _ := windows.UTF16FromString(s)
		procSetTextColor.Call(hdc, color)
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
			uintptr(unsafe.Pointer(&r)), flags)
		return r
	}
	fill(rc, colBg)
	if themeScanlines() {
		for y := rc.Top + 3; y < rc.Bottom; y += 3 {
			fill(rect{Left: rc.Left, Top: y, Right: rc.Right, Bottom: y + 1}, colBgLine)
		}
	}
	brush, _, _ := procCreateSolidBrush.Call(colLine)
	if rgn := swRegion(rc.Right-rc.Left, rc.Bottom-rc.Top, dpi); rgn != 0 {
		procFrameRgn.Call(hdc, rgn, brush, 1, 1)
		procDeleteObject.Call(rgn)
	} else {
		border := rc
		procFrameRect.Call(hdc, uintptr(unsafe.Pointer(&border)), brush)
	}
	procDeleteObject.Call(brush)
	procSetBkMode.Call(hdc, 1)

	look := swLookNow()
	head := px(look.header)
	cy := head / 2
	dot := colDot
	if phase != subPhaseListening && phase != subPhaseApps {
		dot = colAmber
	}
	core := int32(float64(px(look.dotR)) * look.dotRest)
	halo := core
	if themeGlow() {
		halo = core + px(look.halo)
	}
	drawSmoothDot(hdc, px(look.dotX), cy, core, halo, dot, colBg, ovDotGlow)

	procSelectObject.Call(hdc, uiFontDPI(dpi))
	title := hdr.title
	measure := draw(title, rect{}, colGreen, 0x0400|0x0020)
	tr0 := rect{Left: px(look.textX), Top: 0, Right: px(look.textX) + (measure.Right - measure.Left), Bottom: head}
	if look.glowTitle && themeGlow() {
		for _, off := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			draw(title, rect{Left: tr0.Left + off[0], Top: tr0.Top + off[1], Right: tr0.Right + off[0], Bottom: tr0.Bottom + off[1]}, colGreenLo, 0x0020|0x0004)
		}
	}
	draw(title, tr0, colGreen, 0x0020|0x0004)
	sw.followAt = rect{}
	if back {
		mark := tr("sub.follow")
		size := draw(mark, rect{}, colGreen, 0x0400|0x0020)
		at := rect{Left: tr0.Right + px(10), Top: 0, Right: tr0.Right + px(10) + (size.Right - size.Left), Bottom: head}
		if at.Right > rc.Right-px(look.closeL) {
			at.Right = rc.Right - px(look.closeL)
		}
		draw(mark, at, colGreen, 0x0020|0x0004|0x8000)
		fill(rect{Left: at.Left, Top: head/2 + (size.Bottom-size.Top)/2, Right: at.Right, Bottom: head/2 + (size.Bottom-size.Top)/2 + 1}, colGreenDm)
		sw.followAt = at
	} else if code := hdr.codes; code != "" {
		draw(code, rect{Left: tr0.Right + px(10), Top: 0, Right: rc.Right - px(look.closeL), Bottom: head}, colGreenDm, 0x0020|0x0004|0x8000)
	}
	xcol := colGreenDm
	if sw.hover {
		xcol = colGreen
	}
	draw("✕", rect{Left: rc.Right - px(look.closeL), Top: 0, Right: rc.Right - px(look.closeR), Bottom: head}, xcol, 0x0020|0x0004|0x0001)
	fill(rect{Left: px(look.lineX), Top: head, Right: rc.Right - px(look.lineX), Bottom: head + 1}, colLine)

	font := sw.textFont(dpi)
	procSelectObject.Call(hdc, font)
	if !hasText {
		area := rect{Left: px(look.padX), Top: head + px(look.padTop), Right: rc.Right - px(look.padX), Bottom: rc.Bottom - px(look.padBottom)}
		draw(swPhaseText(phase), rect{Left: area.Left, Top: area.Bottom - sw.lineH, Right: area.Right, Bottom: area.Bottom}, colGreenDm, 0x0020|0x0004|0x8000)
		return
	}
	for i, p := range sw.parts {
		sw.drawPart(hdc, font, p, partRows[i], draw)
	}
	if sw.splitY > 0 {
		fill(rect{Left: px(look.lineX), Top: sw.splitY, Right: rc.Right - px(look.lineX), Bottom: sw.splitY + 1}, colLine)
	}
	if sw.colX > 0 {
		top, bottom := sw.colLine()
		fill(rect{Left: sw.colX, Top: top, Right: sw.colX + 1, Bottom: bottom}, colLine)
	}
}

func (sw *subWindow) drawPart(hdc, font uintptr, p *subPart, rows []subtitles.Row, draw func(string, rect, uintptr, uintptr) rect) {
	area := p.area
	lineH := sw.lineH
	if lineH <= 0 {
		lineH = 1
	}
	var lines []swLine
	for _, row := range rows {
		for j, t := range swWrap(hdc, font, row.Text, area.Right-area.Left) {
			lines = append(lines, swLine{text: t, kind: row.Kind, ref: subwin.LineRef{Key: row.Key, Line: j}})
		}
	}
	p.refs = make([]subwin.LineRef, len(lines))
	for i, l := range lines {
		p.refs[i] = l.ref
	}
	p.visible = int((area.Bottom - area.Top) / lineH)
	if p.visible < 1 {
		p.visible = 1
	}
	top := p.scroll.Top(p.refs, p.visible)
	end := top + p.visible
	if end > len(lines) {
		end = len(lines)
	}
	saved, _, _ := procSaveDC.Call(hdc)
	procIntersectClipRect.Call(hdc, uintptr(area.Left), uintptr(area.Top), uintptr(area.Right), uintptr(area.Bottom))
	y := area.Bottom - int32(end-top)*lineH
	for _, l := range lines[top:end] {
		color := colGreen
		if p.dim || l.kind == subtitles.RowHeard {
			color = colGreenDm
		}
		draw(l.text, rect{Left: area.Left, Top: y, Right: area.Right, Bottom: y + lineH}, color, 0x0020|0x0800)
		y += lineH
	}
	procRestoreDC.Call(hdc, saved)
}

func (sw *subWindow) wheel(hwnd uintptr, delta int, sx, sy int32) {
	pt := point{X: sx, Y: sy}
	procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	var target *subPart
	for _, p := range sw.parts {
		if p.contains(pt.Y) {
			target = p
		}
	}
	if sw.columns && len(sw.parts) == 2 {
		target = sw.parts[1]
		if pt.X < sw.colX {
			target = sw.parts[0]
		}
	}
	if target == nil && len(sw.parts) > 0 {
		target = sw.parts[len(sw.parts)-1]
	}
	if target == nil {
		return
	}
	target.wheel += delta
	notches := target.wheel / 120
	target.wheel %= 120
	if notches == 0 {
		return
	}
	target.scroll.Wheel(target.refs, target.visible, -notches*swWheelRows)
	sw.renderNow(hwnd)
}

func (sw *subWindow) follow(hwnd uintptr) {
	for _, p := range sw.parts {
		p.scroll.Follow()
		p.wheel = 0
	}
	sw.renderNow(hwnd)
}

func (sw *subWindow) inFollow(x, y int32) bool {
	r := sw.followAt
	return r.Right > r.Left && x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func (sw *subWindow) busy() bool {
	for _, p := range sw.parts {
		if p.busy {
			return true
		}
	}
	return false
}

func swHasText(rows []subtitles.Row) bool {
	for _, r := range rows {
		if strings.TrimSpace(r.Text) != "" {
			return true
		}
	}
	return false
}

func (sw *subWindow) savePlace() {
	wa, screen := monitorRectsForPoint(sw.x+sw.w/2, sw.y+sw.h/2)
	key := ovplace.ResKey(toPlace(screen))
	f := ovplace.FracOf(sw.x, sw.y, sw.w, sw.h, toPlace(wa))
	sw.mu.Lock()
	if sw.custom == nil {
		sw.custom = map[string]ovplace.Frac{}
	}
	sw.custom[key] = f
	sw.pos = ovPosCustom
	cb := sw.onMoved
	sw.mu.Unlock()
	log.Printf("subtitles: the window was moved to %.3f,%.3f of the %s screen", f.X, f.Y, key)
	if cb != nil {
		go cb(key, f)
	}
}

func (sw *subWindow) resizeTo(hwnd uintptr) {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	wa, _ := monitorRectsForPoint(sw.x+sw.w/2, sw.y+sw.h/2)
	sw.mu.Lock()
	pos := sw.pos
	sw.mu.Unlock()
	l := sw.limits(wa, sw.dpi, sw.lineH)
	r, rows := subwin.Resize(sw.resStart, sw.resEdges, pt.X-sw.resPt.X, pt.Y-sw.resPt.Y, pos, l)
	w, h := r.Right-r.Left, r.Bottom-r.Top
	x, y := r.Left, r.Top
	if pos != ovPosCustom {
		x, y = subwin.Place(pos, toPlace(wa), w, h, scaleDPI(swSideGap, sw.dpi), scaleDPI(swBottomGap, sw.dpi))
	}
	sw.resRows = rows
	if x == sw.x && y == sw.y && w == sw.w && h == sw.h {
		return
	}
	sw.setRect(hwnd, x, y, w, h, sw.lineH, sw.dpi)
	sw.renderNow(hwnd)
}

func (sw *subWindow) endResize() {
	if !sw.resizing {
		return
	}
	sw.saveBox()
	sw.resizing = false
	sw.mu.Lock()
	pos := sw.pos
	sw.mu.Unlock()
	if pos == ovPosCustom {
		sw.savePlace()
	}
}

func swEdgeCursor(edges int) uintptr {
	switch {
	case edges == subwin.EdgeLeft|subwin.EdgeTop, edges == subwin.EdgeRight|subwin.EdgeBottom:
		return 32642
	case edges == subwin.EdgeRight|subwin.EdgeTop, edges == subwin.EdgeLeft|subwin.EdgeBottom:
		return 32643
	case edges&(subwin.EdgeLeft|subwin.EdgeRight) != 0:
		return 32644
	case edges != 0:
		return 32645
	}
	return 0
}

func (sw *subWindow) edgesAt(x, y int32) int {
	return subwin.Hit(x, y, sw.w, sw.h, scaleDPI(swGripDIP, sw.dpi))
}

func (sw *subWindow) headerNow() (bool, string, string) {
	sw.mu.Lock()
	src := sw.src
	sw.mu.Unlock()
	if src == nil {
		return false, "", ""
	}
	return src.windowHeader()
}

func (sw *subWindow) changed() bool {
	phase, hdr, _ := sw.content()
	if phase != sw.lastPhase || hdr.key() != sw.lastHead {
		return true
	}
	for _, p := range sw.parts {
		if !slices.Equal(p.fetch(), p.lastRows) {
			return true
		}
	}
	return false
}

func (sw *subWindow) proc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmSwSet:
		sw.applyState(hwnd)
		return 0
	case wmDpiChanged:
		if sw.shown {
			sw.rescale(hwnd)
		}
		return 0
	case wmSwLayout:
		procSetLayeredWindowAttributes.Call(hwnd, 0, swLookNow().alpha, lwaAlpha)
		if sw.shown {
			sw.setParts()
			sw.layout(hwnd)
			sw.renderNow(hwnd)
		}
		return 0
	case wmTimer:
		if !sw.shown {
			return 0
		}
		sw.ticks++
		if sw.ticks%30 == 0 {
			overlayRaise(hwnd)
		}
		if translated, _, _ := sw.headerNow(); translated != sw.partsTr {
			sw.setParts()
			sw.layout(hwnd)
			sw.renderNow(hwnd)
		}
		x, y := swCursorClient(hwnd)
		hover := sw.inClose(x, y)
		if hover != sw.hover || sw.changed() || time.Since(sw.lastPaint) > time.Second {
			sw.hover = hover
			sw.renderNow(hwnd)
		}
		want := swSlowTick
		if sw.busy() {
			want = swFastTick
		}
		if want != sw.tick {
			sw.tick = want
			procSetTimer.Call(hwnd, swTimerID, uintptr(want), 0)
		}
		return 0
	case wmMouseWheel:
		if sw.shown {
			sw.wheel(hwnd, int(int16(wParam>>16)), int32(int16(lParam&0xFFFF)), int32(int16(lParam>>16&0xFFFF)))
		}
		return 0
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		sw.frame(hwnd, hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmPrintClient:
		sw.render(hwnd, wParam)
		return 0
	case wmMouseActivate:
		return maNoActivate
	case wmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16(lParam >> 16 & 0xFFFF))
		var pt point
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		if edges := sw.edgesAt(x, y); edges != 0 {
			sw.resizing = true
			sw.resEdges = edges
			sw.resStart = ovplace.Rect{Left: sw.x, Top: sw.y, Right: sw.x + sw.w, Bottom: sw.y + sw.h}
			sw.resPt = pt
			wa, _ := monitorRectsForPoint(sw.x+sw.w/2, sw.y+sw.h/2)
			sw.resRows = sw.limits(wa, sw.dpi, sw.lineH).RowsFor(sw.h)
			procSetCapture.Call(hwnd)
			return 0
		}
		if sw.onSplit(y) {
			sw.splitting = true
			procSetCapture.Call(hwnd)
			return 0
		}
		if sw.onColumn(x, y) {
			sw.colMoving = true
			procSetCapture.Call(hwnd)
			return 0
		}
		if sw.inFollow(x, y) {
			sw.follow(hwnd)
			return 0
		}
		if sw.inClose(x, y) {
			return 0
		}
		sw.dragging = true
		sw.dragMoved = false
		sw.dragDX, sw.dragDY = pt.X-sw.x, pt.Y-sw.y
		procSetCapture.Call(hwnd)
		return 0
	case wmMouseMove:
		if sw.splitting {
			_, y := swCursorClient(hwnd)
			sw.splitTo(hwnd, y)
			return 0
		}
		if sw.colMoving {
			x, _ := swCursorClient(hwnd)
			sw.columnTo(hwnd, x)
			return 0
		}
		if sw.resizing {
			sw.resizeTo(hwnd)
			return 0
		}
		if sw.dragging {
			var pt point
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			if sw.rescale(hwnd) {
				return 0
			}
			nx, ny := pt.X-sw.dragDX, pt.Y-sw.dragDY
			if nx != sw.x || ny != sw.y {
				sw.x, sw.y = nx, ny
				sw.dragMoved = true
				procSetWindowPos.Call(hwnd, ^uintptr(0), uintptr(nx), uintptr(ny), 0, 0, swpNoSize|swpNoActivate)
			}
		}
		return 0
	case wmLBtnUp:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16(lParam >> 16 & 0xFFFF))
		if sw.resizing {
			procReleaseCapture.Call()
			sw.endResize()
			return 0
		}
		if sw.splitting {
			sw.splitting = false
			procReleaseCapture.Call()
			sw.saveBox()
			return 0
		}
		if sw.colMoving {
			sw.colMoving = false
			procReleaseCapture.Call()
			sw.saveBox()
			return 0
		}
		if sw.dragging {
			sw.dragging = false
			procReleaseCapture.Call()
			if sw.dragMoved {
				sw.savePlace()
			}
			return 0
		}
		if sw.inClose(x, y) {
			sw.mu.Lock()
			cb := sw.onClose
			sw.mu.Unlock()
			if cb != nil {
				log.Printf("subtitles: closed from the window")
				go cb()
			}
		}
		return 0
	case wmCaptureLost:
		sw.endResize()
		if sw.splitting {
			sw.splitting = false
			sw.saveBox()
		}
		if sw.colMoving {
			sw.colMoving = false
			sw.saveBox()
		}
		if sw.dragging {
			sw.dragging = false
			if sw.dragMoved {
				sw.savePlace()
			}
		}
		return 0
	case wmSetCursor:
		x, y := swCursorClient(hwnd)
		id := uintptr(32512)
		if c := swEdgeCursor(sw.edgesAt(x, y)); c != 0 {
			id = c
		} else if sw.onSplit(y) {
			id = 32645
		} else if sw.onColumn(x, y) {
			id = 32644
		} else if sw.inClose(x, y) || sw.inFollow(x, y) {
			id = 32649
		}
		cur, _, _ := procLoadCursorW.Call(0, id)
		procSetCursor.Call(cur)
		return 1
	case wmChromeRefresh:
		applyChrome(hwnd)
		return 0
	case wmDestroy:
		sw.buf.release()
		swByHwnd.Delete(hwnd)
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

type swDemo struct {
	mu        sync.Mutex
	phase     int
	board     *subtitles.Board
	translate bool
	lang      string
	to        string
}

func (d *swDemo) windowPhase() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.phase
}

func (d *swDemo) windowHeader() (bool, string, string) {
	return d.translate, d.lang, d.to
}

func (d *swDemo) windowLines() []subtitles.Row {
	return d.board.Tail(swKeepRunes).Rows()
}

func (d *swDemo) windowPieces() ([]subtitles.PieceView, bool) {
	return d.board.Pieces()
}

type swDemoPiece struct {
	source string
	text   string
	para   bool
	fail   bool
	burst  bool
}

var swDemoHistory = []swDemoPiece{
	{"Before we start, a few words about the agenda.", "Прежде чем начать, пара слов о повестке.", true, false, false},
	{"We have three topics today,", "Сегодня у нас три темы,", false, false, false},
	{"and the last one will take the most time.", "и последняя займёт больше всего времени.", false, false, false},
	{"First, the release that went out last week.", "Сначала о выпуске, который вышел на прошлой неделе.", true, false, false},
	{"Second, the reports from the support team,", "Затем отчёты команды поддержки,", false, false, false},
	{"who collected the questions people asked most often.", "которая собрала самые частые вопросы.", false, false, false},
	{"And third, the plan for the next two weeks.", "И третья тема — план на следующие две недели.", true, false, false},
	{"Anna prepared the slides for that part,", "Анна подготовила слайды для этой части,", false, false, false},
	{"so she will take over when we get there.", "так что она продолжит, когда мы до неё дойдём.", false, false, false},
	{"Can everyone hear me well?", "Всем меня хорошо слышно?", true, false, false},
}

var swDemoPieces = []swDemoPiece{
	{"Good morning everyone,", "Доброе утро всем,", true, false, false},
	{"thanks for joining the call today, I know it is early for some of you.", "спасибо, что подключились, я знаю, что для некоторых из вас это рано.", false, false, false},
	{"Let us start with a quick look at last week:", "Начнём с короткого обзора прошлой недели:", true, false, false},
	{"the new build went out on Tuesday, and the feedback so far has been better than we expected, especially from the people who use the export every day and from the two teams that tested it first.",
		"новая сборка вышла во вторник, и отзывы пока лучше, чем мы ожидали, особенно от тех, кто каждый день пользуется экспортом, и от двух команд, которые проверяли её первыми.", false, false, true},
	{"Any questions so far?", "", true, true, false},
	{"If not, Anna will walk us through the plan for the next two weeks.", "Если нет, Анна расскажет нам о плане на следующие две недели.", true, false, false},
}

func swDemoScript(d *swDemo) []func() {
	var steps []func()
	idle := func(n int) {
		for i := 0; i < n; i++ {
			steps = append(steps, func() {})
		}
	}
	hearing := func(on bool) { steps = append(steps, func() { d.board.SetHearing(on) }) }
	seq := 0
	steps = append(steps, func() {
		for _, pc := range swDemoHistory {
			seq++
			d.board.AddPiece(seq, pc.para, pc.source)
			d.board.SetPiece(seq, pc.text, subtitles.PieceDone)
			d.board.Add(time.Now(), pc.source)
		}
	})
	first := len(swDemoHistory)
	for round := 0; round < 50; round++ {
		for i, pc := range swDemoPieces {
			n := first + round*len(swDemoPieces) + i + 1
			if pc.para && (round > 0 || i > 0) {
				hearing(false)
				idle(9)
			}
			hearing(true)
			words := strings.Fields(pc.source)
			for k := 1; k <= len(words); k += 2 {
				shown := strings.Join(words[:k], " ")
				steps = append(steps, func() { d.board.SetLive(shown) })
			}
			steps = append(steps, func() {
				d.board.AddPiece(n, pc.para, pc.source)
				d.board.Add(time.Now(), pc.source)
				d.board.SetLive("")
			})
			idle(1)
			steps = append(steps, func() { d.board.SetPiece(n, "", subtitles.PieceRunning) })
			idle(1)
			switch {
			case pc.fail:
				steps = append(steps, func() { d.board.SetPiece(n, "", subtitles.PieceFailed) })
			case pc.burst:
				steps = append(steps, func() { d.board.SetPiece(n, pc.text, subtitles.PieceDone) })
			default:
				tr := strings.Fields(pc.text)
				for k := 3; k < len(tr); k += 3 {
					shown := strings.Join(tr[:k], " ")
					steps = append(steps, func() { d.board.SetPiece(n, shown, subtitles.PieceRunning) })
				}
				steps = append(steps, func() { d.board.SetPiece(n, pc.text, subtitles.PieceDone) })
			}
		}
	}
	return steps
}

var swDemoText = []string{
	"Good morning everyone, thanks for joining the call today.",
	"Let us start with a quick look at what happened last week.",
	"The new build went out on Tuesday and the feedback so far is good.",
	"Two people asked about the export, so we will look at it next.",
	"Before we move on, does anyone have a question about the release?",
	"If not, Anna will walk us through the plan for the next two weeks.",
}

func runSubwindowDemo(args []string) {
	seconds := 30
	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil && n > 0 {
			seconds = n
		}
	}
	translate := len(args) > 1 && strings.TrimSpace(args[1]) != ""
	only := translate && len(args) > 2 && strings.TrimSpace(args[2]) == "only"
	langCode, to, layout := "auto", "ru", subwin.LayoutRows
	if cfg, err := loadConfig("config.json"); err == nil && cfg != nil {
		registerBundledFonts()
		initLang(cfg.UILanguage)
		applyTheme(cfg.Skin, cfg.Theme)
		c := *cfg
		c.SubtitlesTranslationOnly = only
		subWindowConfigure(&c)
		langCode = cfg.SubtitlesLanguage
		layout = subwin.Layout(cfg.SubtitlesLayout)
		if validTranslateLang(cfg.SubtitlesTranslate) {
			to = cfg.SubtitlesTranslate
		}
	}
	demo := &swDemo{phase: subPhaseLoading, board: subtitles.NewBoard(subBoardKeep), translate: translate, lang: langCode, to: to}
	var script []func()
	if translate {
		script = swDemoScript(demo)
	}
	closed := make(chan struct{})
	var once sync.Once
	subWindowShow(demo, func() { once.Do(func() { close(closed) }) }, func(key string, f ovplace.Frac) {
		log.Printf("subwindow: the place %s %.3f,%.3f is not saved by the demo", key, f.X, f.Y)
	}, func(key string, b subwin.Box) {
		log.Printf("subwindow: the size %s %d dip, %d rows, %d above the line, the column border at %d of 1000 is not saved by the demo", key, b.W, b.Rows, b.Top, b.Col)
	})
	if only {
		log.Printf("subwindow: showing the subtitles window with the translation alone for %d s, the %s layout does not apply", seconds, layout)
	} else if translate {
		log.Printf("subwindow: showing the subtitles window with the heard text and the translation, laid out in %s, for %d s", layout, seconds)
	} else {
		log.Printf("subwindow: showing the subtitles window for %d s, the %s layout does not apply", seconds, layout)
	}
	end := time.After(time.Duration(seconds) * time.Second)
	tick := time.NewTicker(220 * time.Millisecond)
	defer tick.Stop()
	started := time.Now()
	sentence, word := 0, 0
	var lineStart time.Time
loop:
	for {
		select {
		case <-closed:
			log.Printf("subwindow: closed with the cross")
			break loop
		case <-end:
			break loop
		case <-tick.C:
		}
		age := time.Since(started)
		demo.mu.Lock()
		switch {
		case age < 1500*time.Millisecond:
			demo.phase = subPhaseLoading
		default:
			demo.phase = subPhaseListening
		}
		demo.mu.Unlock()
		if age < 1500*time.Millisecond {
			continue
		}
		if translate {
			if len(script) > 0 {
				script[0]()
				script = script[1:]
			}
			continue
		}
		words := strings.Fields(swDemoText[sentence%len(swDemoText)])
		if word == 0 {
			lineStart = time.Now()
		}
		word++
		if word > len(words) {
			demo.board.Add(lineStart, strings.Join(words, " "))
			demo.board.SetLive("")
			sentence++
			word = 0
			continue
		}
		demo.board.SetLive(strings.Join(words[:word], " "))
	}
	subWindowHide(demo)
	time.Sleep(300 * time.Millisecond)
	log.Printf("subwindow: done")
}
