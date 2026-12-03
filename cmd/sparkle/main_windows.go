//go:build windows

package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/lumiocraft/sparkle/engine"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW       = user32.NewProc("RegisterClassExW")
	pCreateWindowExW        = user32.NewProc("CreateWindowExW")
	pDefWindowProcW         = user32.NewProc("DefWindowProcW")
	pGetMessageW            = user32.NewProc("GetMessageW")
	pTranslateMessage       = user32.NewProc("TranslateMessage")
	pDispatchMessageW       = user32.NewProc("DispatchMessageW")
	pPostQuitMessage        = user32.NewProc("PostQuitMessage")
	pPostMessageW           = user32.NewProc("PostMessageW")
	pDestroyWindow          = user32.NewProc("DestroyWindow")
	pShowWindow             = user32.NewProc("ShowWindow")
	pSetTimer               = user32.NewProc("SetTimer")
	pKillTimer              = user32.NewProc("KillTimer")
	pGetCursorPos           = user32.NewProc("GetCursorPos")
	pGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	pUpdateLayeredWindow    = user32.NewProc("UpdateLayeredWindow")
	pSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem        = user32.NewProc("GetDpiForSystem")
	pCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	pAppendMenuW            = user32.NewProc("AppendMenuW")
	pTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	pDestroyMenu            = user32.NewProc("DestroyMenu")
	pSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	pCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	pDestroyIcon            = user32.NewProc("DestroyIcon")
	pRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	pLoadCursorW            = user32.NewProc("LoadCursorW")
	pAttachConsole          = kernel32.NewProc("AttachConsole")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap           = gdi32.NewProc("CreateBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW           = kernel32.NewProc("CreateMutexW")
	pShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExTransparent  = 0x00000020
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	wsExNoActivate   = 0x08000000
	swHide           = 0
	swShowNoActivate = 4
	ulwAlpha         = 2
	wmDestroy        = 0x0002
	wmCommand        = 0x0111
	wmTimer          = 0x0113
	wmApp            = 0x8000
	wmTray           = wmApp + 1
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmNull           = 0x0000
	mfString         = 0x0000
	mfGrayed         = 0x0001
	mfChecked        = 0x0008
	mfSeparator      = 0x0800
	tpmRightButton   = 0x0002
	tpmBottomAlign   = 0x0020
	nimAdd           = 0
	nimDelete        = 2
	nifMessage       = 1
	nifIcon          = 2
	nifTip           = 4
	idcArrow         = 32512

	idTheme0  = 100
	idPause   = 200
	idStartup = 201
	idQuit    = 299

	timerID      = 1
	activeTickMS = 16
	idleTickMS   = 40
	runKey       = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	runValue     = "Sparkle"
	oldRunValue  = "LumioSparkle" // what older builds wrote; migrated on sight
)

type point struct{ X, Y int32 }
type size struct{ CX, CY int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type blendFunction struct {
	BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes, Bits  uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type iconInfo struct {
	IsIcon   int32
	XHotspot uint32
	YHotspot uint32
	Mask     uintptr
	Color    uintptr
}

type guid struct {
	D1 uint32
	D2 uint16
	D3 uint16
	D4 [8]byte
}

type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        guid
	BalloonIcon     uintptr
}

type app struct {
	hwnd       uintptr
	eng        *engine.Engine
	cfg        config
	icon       uintptr
	taskbarMsg uint32
	memDC      uintptr
	dib        uintptr
	oldBmp     uintptr
	dibW, dibH int
	bits       unsafe.Pointer
	visible    bool
	last       time.Time
	tickMS     uint32
	dpiScale   float64
	trayAdded  bool
	cursorFn   func() (int, int, bool)
	lastErr    error
}

var theApp *app

func runOverlay(cfg config) error { return runApp(cfg, false) }

// runSelfTest drives the real window, pixel buffer and UpdateLayeredWindow
// path with a synthetic cursor and fails loudly if anything goes wrong.
func runSelfTest(cfg config) error { return runApp(cfg, true) }

func init() {
	// the exe is a GUI program; reattach to the parent console so --version and errors still print
	if r, _, _ := pAttachConsole.Call(^uintptr(0)); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout, os.Stderr = f, f
		}
	}
}

func realCursor() (int, int, bool) {
	var pt point
	if r, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return 0, 0, false
	}
	return int(pt.X), int(pt.Y), true
}

func debugLog(text string) {
	p := os.Getenv("LUMIOCRAFT_DEBUG_LOG")
	if p == "" {
		p = os.Getenv("LUMIO_DEBUG_LOG") // older builds
	}
	if p == "" {
		return
	}
	if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, time.Now().Format(time.RFC3339), text)
		f.Close()
	}
}

func runApp(cfg config, selfTest bool) error {
	runtime.LockOSThread()

	name, _ := syscall.UTF16PtrFromString(`Local\SparkleSingleInstance`)
	_, _, errno := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if errno == syscall.Errno(183) && !selfTest { // ERROR_ALREADY_EXISTS
		return errors.New("Sparkle is already running (look for the star in the tray)")
	}

	pSetProcessDPIAware.Call()
	scale := 1.0
	if pGetDpiForSystem.Find() == nil {
		if dpi, _, _ := pGetDpiForSystem.Call(); dpi >= 96 {
			scale = float64(dpi) / 96
		}
	}

	theme, _ := engine.ParseTheme(cfg.Theme)
	a := &app{
		eng:      engine.New(uint64(time.Now().UnixNano()), theme),
		cfg:      cfg,
		dpiScale: scale,
		tickMS:   idleTickMS,
		last:     time.Now(),
	}
	a.eng.SetScale(scale)
	a.cursorFn = realCursor
	theApp = a

	hInst, _, _ := pGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("SparkleOverlay")
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	wc := wndClassEx{
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  hInst,
		Cursor:    cursor,
		ClassName: className,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if r, _, e := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %v", e)
	}
	title, _ := syscall.UTF16PtrFromString("Sparkle")
	hwnd, _, e := pCreateWindowExW.Call(
		wsExLayered|wsExTransparent|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		wsPopup, 0, 0, 1, 1, 0, 0, hInst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", e)
	}
	a.hwnd = hwnd

	tb, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tb)))
	a.taskbarMsg = uint32(r)

	a.icon = makeIcon()
	if selfTest {
		return a.selfTest()
	}
	a.addTray()
	pSetTimer.Call(hwnd, timerID, uintptr(a.tickMS), 0)

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	a.freeDIB()
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
	}
	return nil
}

func wndProc(hwnd, message, wparam, lparam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(message) {
		case wmTimer:
			if wparam == timerID {
				a.tick()
				return 0
			}
		case wmTray:
			switch uint32(lparam) {
			case wmRButtonUp:
				a.showMenu()
			case wmLButtonUp:
				a.togglePause()
			}
			return 0
		case wmCommand:
			a.command(int(wparam & 0xFFFF))
			return 0
		case wmDestroy:
			pKillTimer.Call(hwnd, timerID)
			a.removeTray()
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbarMsg != 0 && uint32(message) == a.taskbarMsg {
			a.trayAdded = false
			a.addTray() // Explorer restarted, put the icon back
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, message, wparam, lparam)
	return r
}

func (a *app) setTick(ms uint32) {
	if a.tickMS != ms {
		a.tickMS = ms
		pSetTimer.Call(a.hwnd, timerID, uintptr(ms), 0)
	}
}

func (a *app) hide() {
	if a.visible {
		pShowWindow.Call(a.hwnd, swHide)
		a.visible = false
	}
	if a.dibW*a.dibH > 512*512 { // give big buffers back while idle
		a.freeDIB()
	}
}

func sysMetric(i uintptr) int {
	r, _, _ := pGetSystemMetrics.Call(i)
	return int(int32(r))
}

func (a *app) tick() {
	defer func() {
		if r := recover(); r != nil { // a drawing glitch must never kill the tray app
			a.lastErr = fmt.Errorf("tick panic: %v", r)
			debugLog(a.lastErr.Error())
		}
	}()
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now

	if a.cfg.Paused {
		a.hide()
		a.setTick(idleTickMS * 3)
		return
	}
	cx, cy, ok := a.cursorFn()
	if !ok {
		return // secure desktop or locked screen
	}
	a.eng.Step(dt, float64(cx), float64(cy))

	vx, vy := sysMetric(76), sysMetric(77)
	vw, vh := sysMetric(78), sysMetric(79)
	x0, y0, x1, y1, ok := a.eng.Bounds(vx, vy, vx+vw, vy+vh)
	if !ok {
		a.hide()
		a.setTick(idleTickMS)
		return
	}
	w, h := x1-x0, y1-y0
	if !a.ensureDIB(w, h, vw, vh) {
		return
	}
	fr := &engine.Frame{W: w, H: h, Stride: a.dibW, Pix: unsafe.Slice((*byte)(a.bits), a.dibW*a.dibH*4)}
	a.eng.Render(fr, x0, y0)

	dst := point{int32(x0), int32(y0)}
	sz := size{int32(w), int32(h)}
	src := point{}
	bf := blendFunction{BlendOp: 0, SourceConstantAlpha: 255, AlphaFormat: 1}
	r, _, e := pUpdateLayeredWindow.Call(a.hwnd, 0,
		uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)),
		a.memDC, uintptr(unsafe.Pointer(&src)), 0,
		uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	if r == 0 {
		a.lastErr = fmt.Errorf("UpdateLayeredWindow failed: %v", e)
		debugLog(a.lastErr.Error())
		return
	}
	a.lastErr = nil
	if !a.visible {
		pShowWindow.Call(a.hwnd, swShowNoActivate)
		a.visible = true
	}
	a.setTick(activeTickMS)
}

// ensureDIB makes sure the pixel buffer is at least w by h.
func (a *app) ensureDIB(w, h, maxW, maxH int) bool {
	if a.dib != 0 && w <= a.dibW && h <= a.dibH {
		return true
	}
	nw, nh := (w+63)/64*64, (h+63)/64*64
	if maxW > 0 && nw > maxW+64 {
		nw = maxW + 64
	}
	if maxH > 0 && nh > maxH+64 {
		nh = maxH + 64
	}
	if nw < w || nh < h {
		return false
	}
	a.freeDIB()
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	bmi := bitmapInfoHeader{Width: int32(nw), Height: -int32(nh), Planes: 1, Bits: 32}
	bmi.Size = uint32(unsafe.Sizeof(bmi))
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bmi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		pDeleteDC.Call(dc)
		return false
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	a.memDC, a.dib, a.oldBmp, a.bits, a.dibW, a.dibH = dc, bmp, old, bits, nw, nh
	return true
}

func (a *app) freeDIB() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
	}
	if a.dib != 0 {
		pDeleteObject.Call(a.dib)
	}
	if a.memDC != 0 {
		pDeleteDC.Call(a.memDC)
	}
	a.memDC, a.dib, a.oldBmp, a.bits, a.dibW, a.dibH = 0, 0, 0, nil, 0, 0
}

// ---- tray icon and menu ----

func (a *app) addTray() {
	if a.trayAdded {
		return
	}
	var nid notifyIconData
	nid.Size = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = a.hwnd
	nid.ID = 1
	nid.Flags = nifMessage | nifIcon | nifTip
	nid.CallbackMessage = wmTray
	nid.Icon = a.icon
	copy(nid.Tip[:127], syscall.StringToUTF16("Sparkle"))
	r, _, _ := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	a.trayAdded = r != 0
}

func (a *app) removeTray() {
	var nid notifyIconData
	nid.Size = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = a.hwnd
	nid.ID = 1
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	a.trayAdded = false
}

func appendMenu(menu uintptr, flags uintptr, id uintptr, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	pAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(p)))
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	appendMenu(menu, mfString|mfGrayed, 0, "Sparkle "+version)
	appendMenu(menu, mfSeparator, 0, "")
	cur, _ := engine.ParseTheme(a.cfg.Theme)
	for i, t := range engine.Themes() {
		fl := uintptr(mfString)
		if t == cur {
			fl |= mfChecked
		}
		appendMenu(menu, fl, uintptr(idTheme0+i), t.String())
	}
	appendMenu(menu, mfSeparator, 0, "")
	fl := uintptr(mfString)
	if a.cfg.Paused {
		fl |= mfChecked
	}
	appendMenu(menu, fl, idPause, "Pause")
	fl = mfString
	if startupEnabled() {
		fl |= mfChecked
	}
	appendMenu(menu, fl, idStartup, "Start with Windows")
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd) // required so the menu closes when you click away
	pTrackPopupMenu.Call(menu, tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessageW.Call(a.hwnd, wmNull, 0, 0)
}

func (a *app) command(id int) {
	switch {
	case id >= idTheme0 && id < idTheme0+len(engine.Themes()):
		t := engine.Themes()[id-idTheme0]
		a.eng.SetTheme(t)
		a.cfg.Theme = t.String()
		_ = a.cfg.save()
	case id == idPause:
		a.togglePause()
	case id == idStartup:
		setStartup(!startupEnabled())
	case id == idQuit:
		pDestroyWindow.Call(a.hwnd)
	}
}

func (a *app) togglePause() {
	a.cfg.Paused = !a.cfg.Paused
	a.eng.Clear()
	_ = a.cfg.save()
}

// ---- start with Windows (per user, no admin rights needed) ----

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

func startupEnabled() bool {
	if hiddenCmd("reg", "query", runKey, "/v", runValue).Run() == nil {
		return true
	}
	// An older build registered the old value name; treat it as on and move it.
	if hiddenCmd("reg", "query", runKey, "/v", oldRunValue).Run() == nil {
		setStartup(true)
		return true
	}
	return false
}

func setStartup(on bool) {
	if on {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		_ = hiddenCmd("reg", "add", runKey, "/v", runValue, "/t", "REG_SZ", "/d", `"`+exe+`"`, "/f").Run()
		_ = hiddenCmd("reg", "delete", runKey, "/v", oldRunValue, "/f").Run()
		return
	}
	_ = hiddenCmd("reg", "delete", runKey, "/v", runValue, "/f").Run()
	_ = hiddenCmd("reg", "delete", runKey, "/v", oldRunValue, "/f").Run()
}

// ---- tray icon artwork: a cream star on a flat terracotta disc ----

func makeIcon() uintptr {
	const n = 32
	hdc, _, _ := pCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return 0
	}
	defer pDeleteDC.Call(hdc)
	bmi := bitmapInfoHeader{Width: n, Height: -n, Planes: 1, Bits: 32}
	bmi.Size = uint32(unsafe.Sizeof(bmi))
	var bits unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 || bits == nil {
		return 0
	}
	defer pDeleteObject.Call(color)
	px := unsafe.Slice((*byte)(bits), n*n*4)
	copy(px, iconPixels(n))
	mask := make([]byte, n*4) // 1 bit per pixel, 32 pixels = 4 bytes per row; all zero
	hMask, _, _ := pCreateBitmap.Call(n, n, 1, 1, uintptr(unsafe.Pointer(&mask[0])))
	if hMask == 0 {
		return 0
	}
	defer pDeleteObject.Call(hMask)
	ii := iconInfo{IsIcon: 1, Mask: hMask, Color: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return icon
}

// iconPixels returns n by n premultiplied BGRA pixels.
func iconPixels(n int) []byte {
	out := make([]byte, n*n*4)
	c := float64(n) / 2
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := (float64(x)+0.5-c)/c, (float64(y)+0.5-c)/c
			d := math.Hypot(dx, dy)
			disc := math.Min(1, math.Max(0, (0.97-d)*c))  // anti aliased edge
			r, g, b := 0xD9/255.0, 0x62/255.0, 0x2B/255.0 // terracotta #D9622B
			f := math.Sqrt(math.Abs(dx/0.78)) + math.Sqrt(math.Abs(dy/0.78))
			star := math.Min(1, math.Max(0, (1.0-f)*3))
			cr, cg, cb := 0xF4/255.0, 0xED/255.0, 0xE1/255.0 // cream #F4EDE1
			r, g, b = r+(cr-r)*star, g+(cg-g)*star, b+(cb-b)*star
			o := (y*n + x) * 4
			out[o+0] = byte(b*disc*255 + 0.5)
			out[o+1] = byte(g*disc*255 + 0.5)
			out[o+2] = byte(r*disc*255 + 0.5)
			out[o+3] = byte(disc*255 + 0.5)
		}
	}
	return out
}

func (a *app) selfTest() error {
	if a.icon == 0 {
		return errors.New("selftest: could not create the tray icon")
	}
	sawVisible := false
	x, y := 400, 400
	a.cursorFn = func() (int, int, bool) { return x, y, true }
	a.tick() // first call only records the position
	frames := 0
	for _, th := range engine.Themes() {
		a.command(idTheme0 + int(th))
		for i := 0; i < 50; i++ {
			x = 400 + int(300*math.Sin(float64(frames)/20))
			y = 400 + int(150*math.Sin(float64(frames)/9))
			a.tick()
			if a.lastErr != nil {
				return fmt.Errorf("selftest: theme %v frame %d: %w", th, i, a.lastErr)
			}
			if a.visible {
				sawVisible = true
			}
			frames++
			time.Sleep(16 * time.Millisecond)
		}
	}
	if !sawVisible {
		return errors.New("selftest: overlay never became visible")
	}
	// pause hides the overlay and resume brings it back
	a.togglePause()
	a.tick()
	if a.visible {
		return errors.New("selftest: overlay still visible while paused")
	}
	a.togglePause()
	// a huge jump must not break anything
	x, y = 100, 100
	a.tick()
	for i := 0; i < 400 && a.visible; i++ { // let everything fade out
		time.Sleep(16 * time.Millisecond)
		a.tick()
	}
	if a.visible {
		return errors.New("selftest: overlay never hid after the trail faded")
	}
	a.freeDIB()
	fmt.Printf("selftest ok: %d frames, all themes, pause/resume, fade out\n", frames)
	return nil
}
