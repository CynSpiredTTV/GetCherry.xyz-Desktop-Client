//go:build windows

// The updater's own window. It is drawn with plain Win32 calls, so the updater needs no extra dependency and no
// console: two black CMD windows during an update look alarming, one small dark panel that says what is happening
// does not.
package main

import (
	"fmt"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")

	pSetProcessDPIAware    = user32.NewProc("SetProcessDPIAware")
	pRegisterClassExW      = user32.NewProc("RegisterClassExW")
	pCreateWindowExW       = user32.NewProc("CreateWindowExW")
	pDefWindowProcW        = user32.NewProc("DefWindowProcW")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pShowWindow            = user32.NewProc("ShowWindow")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pGetMessageW           = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessageW      = user32.NewProc("DispatchMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pPostMessageW          = user32.NewProc("PostMessageW")
	pInvalidateRect        = user32.NewProc("InvalidateRect")
	pBeginPaint            = user32.NewProc("BeginPaint")
	pEndPaint              = user32.NewProc("EndPaint")
	pGetClientRect         = user32.NewProc("GetClientRect")
	pAdjustWindowRectEx    = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pLoadCursorW           = user32.NewProc("LoadCursorW")
	pFillRect              = user32.NewProc("FillRect")
	pDrawTextW             = user32.NewProc("DrawTextW")
	pExtractIconExW        = shell32.NewProc("ExtractIconExW")
	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pBitBlt                 = gdi32.NewProc("BitBlt")
)

// The window's colours, taken from the app's own theme.
const (
	colBG      = 0x00151115 // #151115
	colInk     = 0x00E9EDF3 // #f3ede9
	colInk2    = 0x00BAB9C4 // #c4b9ba, blue and red swapped: COLORREF is BGR
	colInk3    = 0x0086818D // #8d8186
	colCherry  = 0x004B31E0 // #e0314b
	colTrack   = 0x00332C34 // #342c33
	colBad     = 0x005E7DF0 // #f07d5e
	colBadText = 0x008D8DC4 // #c48d8d
)

const (
	wmDestroy = 0x0002
	wmPaint   = 0x000F
	wmClose   = 0x0010
	wmKeyDown = 0x0100
	wmEraseBK = 0x0014

	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	swShow      = 5
	vkEsc       = 0x1B
	idcArrow    = 32512
	nullPen     = 8
	dtLeft      = 0x0000
	dtCenter    = 0x0001
	dtRight     = 0x0002
	dtVCenter   = 0x0004
	dtSingle    = 0x0020
	dtNoPrefix  = 0x0800
	srcCopy     = 0x00CC0020
	transparent = 1
)

// clientW and clientH are the window's inside size in pixels.
const (
	clientW = 620
	clientH = 330
)

type rect struct{ Left, Top, Right, Bottom int32 }

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type winMsg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

type paintStruct struct {
	Hdc       windows.Handle
	Erase     int32
	RcPaint   rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

// Art is the cherries, drawn as text so it needs no image file: two stems, two berries.
var art = []string{
	`            ||            `,
	`          ,/  \,          `,
	`         /      \         `,
	`        /        \        `,
	`       /          \       `,
	`     ,--.        ,--.     `,
	`    /    \      /    \    `,
	`   |      |    |      |   `,
	`    \    /      \    /    `,
	`     '--'        '--'     `,
}

// artFontSize and artLineHeight set how big the cherries are drawn.
const artFontSize = 15
const artLineHeight = 15

// view is the window and what it shows. The install runs on another goroutine and calls set/fail/finish; the
// window itself is drawn on the thread that owns it.
type view struct {
	mu       sync.Mutex
	hwnd     windows.Handle
	proc     uintptr // the window procedure, kept alive for the life of the window
	version  string
	status   string
	detail   string // the reason, on a failed update
	percent  int
	failed   bool
	closable bool
}

var current *view // only the window thread touches the window; this is read from the window procedure

// newView makes and shows the window. A zero handle means it could not be made and the caller should run silently.
func newView(version, appDir string) *view {
	pSetProcessDPIAware.Call()

	v := &view{version: version, status: "Starting…"}
	var inst windows.Handle
	windows.GetModuleHandleEx(0, nil, &inst)
	className := utf16("CherryUpdaterWindow")

	v.proc = windows.NewCallback(v.handleMessage)

	var wc wndClassEx
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.Style = csHRedraw | csVRedraw
	wc.WndProc = v.proc
	wc.Instance = inst
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	wc.Cursor = windows.Handle(cursor)
	bg, _, _ := pCreateSolidBrush.Call(colBG)
	wc.Background = windows.Handle(bg)
	wc.ClassName = className
	// Use the app's own icon, so the window looks like Cherry rather than a generic program.
	if appDir != "" {
		var large, small uintptr
		pExtractIconExW.Call(uintptr(unsafe.Pointer(utf16(appDirPath(appDir)))), 0,
			uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
		if small != 0 {
			wc.Icon = windows.Handle(large)
			wc.IconSm = windows.Handle(small)
		}
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uint32(wsCaption | wsSysMenu | wsMinimizeBox)
	r := rect{0, 0, clientW, clientH}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, 0)
	w, h := int32(r.Right-r.Left), int32(r.Bottom-r.Top)
	screenW, _, _ := pGetSystemMetrics.Call(0)
	screenH, _, _ := pGetSystemMetrics.Call(1)
	x := (int32(screenW) - w) / 2
	y := (int32(screenH) - h) / 3

	hwnd, _, _ := pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16("Cherry Updater"))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		0, 0, uintptr(inst), 0)
	if hwnd == 0 {
		return v
	}
	v.hwnd = windows.Handle(hwnd)
	current = v

	// A dark title bar, where Windows offers one. Both calls are allowed to fail on older versions.
	dark := int32(1)
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	pDwmSetWindowAttribute.Call(hwnd, 19, uintptr(unsafe.Pointer(&dark)), 4)
	caption := uint32(colBG)
	pDwmSetWindowAttribute.Call(hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)

	pShowWindow.Call(hwnd, swShow)
	pSetForegroundWindow.Call(hwnd)
	return v
}

// run shows the window until it is closed. It blocks the calling goroutine.
func (v *view) run() {
	if v.hwnd == 0 {
		return
	}
	var m winMsg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// set changes the line under the cherries and the bar. Safe from another goroutine.
func (v *view) set(status string, percent int) {
	v.mu.Lock()
	v.status, v.percent = status, percent
	v.mu.Unlock()
	v.redraw()
}

// fail shows why the update stopped and lets the window be closed.
func (v *view) fail(status, detail string) {
	v.mu.Lock()
	v.status, v.detail, v.failed, v.closable = status, detail, true, true
	v.mu.Unlock()
	v.redraw()
}

// finish shows the last line, then closes the window.
func (v *view) finish() {
	v.set("Done. Cherry Desktop is starting…", 100)
	if v.hwnd != 0 {
		time.Sleep(1200 * time.Millisecond)
	}
	v.close()
}

// workDone is called when the background work has ended. A success closes the window; a failure leaves it up so
// the reason can be read, with the Close button (or Escape) allowed.
func (v *view) workDone() {
	v.mu.Lock()
	ok := !v.failed
	v.mu.Unlock()
	if ok {
		v.finish()
	}
}

// close asks the window to go away.
func (v *view) close() {
	v.mu.Lock()
	v.closable = true
	v.mu.Unlock()
	if v.hwnd != 0 {
		pPostMessageW.Call(uintptr(v.hwnd), wmClose, 0, 0)
	}
}

func (v *view) redraw() {
	if v.hwnd != 0 {
		pInvalidateRect.Call(uintptr(v.hwnd), 0, 0)
	}
}

func (v *view) handleMessage(hwnd, m, wparam, lparam uintptr) uintptr {
	switch uint32(m) {
	case wmPaint:
		v.paint(windows.Handle(hwnd))
		return 0
	case wmEraseBK:
		return 1 // the paint fills every pixel
	case wmClose:
		v.mu.Lock()
		ok := v.closable
		v.mu.Unlock()
		if ok {
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmKeyDown:
		if wparam == vkEsc {
			v.mu.Lock()
			ok := v.closable
			v.mu.Unlock()
			if ok {
				pDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wparam, lparam)
	return r
}

// paint draws the whole window into an off-screen copy first, so a redraw does not flicker.
func (v *view) paint(hwnd windows.Handle) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

	var cr rect
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&cr)))
	w, h := cr.Right, cr.Bottom
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(dc, uintptr(w), uintptr(h))
	old, _, _ := pSelectObject.Call(mem, bmp)
	v.draw(windows.Handle(mem), w, h)
	pBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, srcCopy)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
}

func (v *view) draw(dc windows.Handle, w, h int32) {
	v.mu.Lock()
	status, detail, percent, failed, version := v.status, v.detail, v.percent, v.failed, v.version
	v.mu.Unlock()

	fill(dc, rect{0, 0, w, h}, colBG)

	artFont := font(artFontSize, 400, "Consolas")
	for i, line := range art {
		text(dc, line, artFont, colCherry, rect{24, 20 + int32(i)*artLineHeight, 240, 20 + int32(i)*artLineHeight + artLineHeight}, dtLeft|dtSingle|dtNoPrefix)
	}
	deleteFont(artFont)

	titleFont := font(26, 600, "Segoe UI")
	text(dc, "Cherry Updater", titleFont, colInk, rect{246, 54, w - 24, 92}, dtLeft|dtSingle|dtNoPrefix)
	deleteFont(titleFont)

	sub := "Cherry Desktop"
	if version != "" {
		sub = "Updating Cherry Desktop to " + version
	}
	subFont := font(12, 400, "Segoe UI")
	text(dc, sub, subFont, colInk3, rect{248, 88, w - 24, 108}, dtLeft|dtSingle|dtNoPrefix)
	deleteFont(subFont)

	// The status line, and the percentage at the right of it.
	statusFont := font(13, 400, "Segoe UI")
	color := uint32(colInk2)
	if failed {
		color = colBadText
	}
	text(dc, status, statusFont, color, rect{40, 176, w - 90, 198}, dtLeft|dtSingle|dtNoPrefix|0x2000 /*DT_END_ELLIPSIS*/)
	if detail != "" {
		// A second line, wrapped, for a short explanation. The window is not allowed to grow.
		text(dc, detail, statusFont, colInk3, rect{40, 196, w - 40, 232}, dtLeft|dtNoPrefix|0x0010 /*DT_WORDBREAK*/)
	}
	deleteFont(statusFont)

	pctFont := font(12, 400, "Segoe UI")
	pct := fmt.Sprintf("%d%%", percent)
	if failed {
		pct = ""
	}
	text(dc, pct, pctFont, colInk3, rect{40, 176, w - 40, 198}, dtRight|dtSingle|dtNoPrefix)
	deleteFont(pctFont)

	// The bar: a rounded track with a rounded fill.
	bar := rect{40, 244, w - 40, 256}
	roundFill(dc, bar, 12, colTrack)
	inner := bar.Right - bar.Left
	filled := int32(0)
	if percent > 0 {
		filled = inner * int32(percent) / 100
	}
	if filled > 0 {
		if filled < 12 {
			filled = 12
		}
		barColor := uint32(colCherry)
		if failed {
			barColor = colBad
		}
		roundFill(dc, rect{bar.Left, bar.Top, bar.Left + filled, bar.Bottom}, 12, barColor)
	}

	foot := "Do not close this window. Cherry Desktop starts again on its own."
	if failed {
		foot = "Your version still works and has been started again. You can close this window."
	}
	footFont := font(11, 400, "Segoe UI")
	text(dc, foot, footFont, colInk3, rect{40, h - 42, w - 40, h - 24}, dtCenter|dtSingle|dtNoPrefix)
	deleteFont(footFont)
}

// ---- small wrappers around the Win32 calls ----

func utf16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func appDirPath(dir string) string {
	return dir + `\CherryDesktop.exe`
}

func fill(dc windows.Handle, r rect, color uint32) {
	brush, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pFillRect.Call(uintptr(dc), uintptr(unsafe.Pointer(&r)), brush)
	pDeleteObject.Call(brush)
}

func roundFill(dc windows.Handle, r rect, radius int32, color uint32) {
	if r.Right <= r.Left {
		return
	}
	brush, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pen, _, _ := pGetStockObject.Call(nullPen)
	oldBrush, _, _ := pSelectObject.Call(uintptr(dc), brush)
	oldPen, _, _ := pSelectObject.Call(uintptr(dc), pen)
	pRoundRect.Call(uintptr(dc), uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(radius), uintptr(radius))
	pSelectObject.Call(uintptr(dc), oldBrush)
	pSelectObject.Call(uintptr(dc), oldPen)
	pDeleteObject.Call(brush)
}

func text(dc windows.Handle, s string, f windows.Handle, color uint32, r rect, flags uint32) {
	if s == "" {
		return
	}
	pSelectObject.Call(uintptr(dc), uintptr(f))
	pSetTextColor.Call(uintptr(dc), uintptr(color))
	pSetBkMode.Call(uintptr(dc), transparent)
	pDrawTextW.Call(uintptr(dc), uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags))
}

func font(size, weight int32, face string) windows.Handle {
	h, _, _ := pCreateFontW.Call(
		uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0,
		0 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0,
		uintptr(unsafe.Pointer(utf16(face))))
	return windows.Handle(h)
}

func deleteFont(f windows.Handle) { pDeleteObject.Call(uintptr(f)) }
