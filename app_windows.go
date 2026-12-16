package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const (
	phIdle = iota
	phCountdown
	phRun
)

// идентификаторы кликабельных областей
const (
	idStart     = 10
	idSize0     = 20 // 20..22
	idColor0    = 30 // 30..33
	idSound     = 40
	idFull      = 41
	idAuthor    = 60
	idDur0      = 70  // 70..72
	idCross0    = 80  // 80..83
	idCrossTint = 84  // галочка «прицел в цвет целей»
	idSnd0      = 90  // 90..93 — вариант звука попадания
	idReset     = 100 // «Сброс» на экране результатов
)

const (
	fSmall = iota
	fNorm
	fBold
	fSection
	fTitle
	fBig
	fHuge
	fCenter
	numFonts
)

var (
	colBG      = rgb(20, 22, 28)
	colPanel   = rgb(28, 31, 39)
	colPanel2  = rgb(38, 42, 53)
	colBorder  = rgb(54, 59, 73)
	colText    = rgb(231, 234, 241)
	colMuted   = rgb(139, 147, 165)
	colAccent  = rgb(108, 123, 255)
	colAccentH = rgb(134, 147, 255)
	colGood    = rgb(76, 195, 138)
	colBad     = rgb(240, 98, 98)
	colField   = rgb(11, 12, 16)
	colRed     = rgb(190, 40, 48)
	colGreen   = rgb(40, 170, 90)
	colAmber   = rgb(196, 124, 28)

	targetColors = [4]uint32{rgb(58, 214, 120), rgb(240, 84, 84), rgb(246, 204, 66), rgb(64, 200, 240)}
	baseRadius   = [3]float64{14, 22, 32}
	sizeNames    = [3]string{"Малые", "Средние", "Большие"}
	crossNames   = [4]string{"Крест", "Точка", "Кольцо", "Курсор"}
	soundNames   = [4]string{"Клик", "Дзынь", "Бас", "Пик"}
)

type burst struct{ x, y, r, t float64 }

type region struct{ x, y, w, h, id int }
type frect struct{ x, y, w, h int }

type App struct {
	hwnd       uintptr
	sc         float64
	cw, ch     int
	minW, minH int
	t0         time.Time
	store      *Store

	// упражнение
	phase   int
	selMode Mode
	curMode Mode
	curDur  int
	sess    *Session
	cdStart float64
	warmIdx int
	warmRes []string

	bannerLines  []string
	bannerRecord bool

	// карта кликов последнего раунда и эффекты попаданий
	heatHit, heatMiss []Pt
	heatF             Field
	fx                []burst
	hitT              float64

	// демо-режим (запуск с --demo): бот играет сам, для записи GIF
	demo demoBot

	// полный экран
	fs       bool
	fsRect   rect
	fsStyle  uintptr
	fsZoomed bool
	fsMon    rect

	// отрисовка
	dc      uintptr
	memDC   uintptr
	bmp     uintptr
	oldBmp  uintptr
	bw, bh  int
	fonts   [numFonts]uintptr
	brushes map[uint32]uintptr
	pens    map[uint32]uintptr
	gp      uintptr
	gdipOK  bool
	gdipTok uintptr
	regions []region
	hot     int
}

var (
	app        *App
	hitWavs    [4][]byte
	panicShown bool
	wndProcPtr = syscall.NewCallback(wndProc)
)

func (a *App) s(v int) int  { return int(float64(v)*a.sc + 0.5) }
func (a *App) now() float64 { return time.Since(a.t0).Seconds() }
func (a *App) sbW() int     { return a.s(250) }

// ---------- запуск ----------

func newApp() *App {
	a := &App{t0: time.Now(), hot: -1, brushes: map[uint32]uintptr{}, pens: map[uint32]uintptr{}}
	path := storePath()
	if demoRequested() {
		a.demo.on = true
		path = demoStorePath() // настоящие рекорды не трогаем
	}
	a.store = LoadStore(path)
	a.selMode = ModeGridshot
	hdc, _, _ := pGetDC.Call(0)
	dpi, _, _ := pGetDeviceCaps.Call(hdc, logPixelsX)
	pReleaseDC.Call(0, hdc)
	a.sc = 1
	if dpi >= 96 {
		a.sc = float64(dpi) / 96
	}
	hitWavs = makeWavs()
	return a
}

func (a *App) createFonts() {
	spec := [numFonts][2]int{{13, 400}, {15, 400}, {15, 700}, {18, 700}, {28, 700}, {22, 700}, {120, 700}, {56, 700}}
	for i, sp := range spec {
		h := -a.s(sp[0])
		f, _, _ := pCreateFontW.Call(uintptr(h), 0, 0, 0, uintptr(sp[1]), 0, 0, 0, 1, 0, 0, 5, 0,
			uintptr(unsafe.Pointer(u16("Segoe UI"))))
		a.fonts[i] = f
	}
}

func (a *App) create() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cur, _, _ := pLoadCursorW.Call(0, idcArrow)
	wc := wndClassEx{
		Style: csHRedraw | csVRedraw, WndProc: wndProcPtr, Instance: inst, Cursor: cur,
		ClassName: u16("AimTrainerWnd"),
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uintptr(wsOverlappedWindow | wsClipChildren)
	outer := func(cw, ch int) (int, int) {
		r := rect{0, 0, int32(cw), int32(ch)}
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
		return int(r.Right - r.Left), int(r.Bottom - r.Top)
	}
	w, h := outer(a.s(1120), a.s(720))
	a.minW, a.minH = outer(a.s(1000), a.s(700))
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	hw, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("AimTrainerWnd"))),
		uintptr(unsafe.Pointer(u16("AimTrainer"))), style,
		uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(h)), 0, 0, inst, 0)
	a.hwnd = hw
	a.createFonts()

	a.initGdiplus()
	pSetTimer.Call(a.hwnd, 1, 10, 0)
	pShowWindow.Call(a.hwnd, swShow)
	pUpdateWindow.Call(a.hwnd)
	if a.store.Settings.Fullscreen {
		a.enterFullscreen()
	}
}

func (a *App) initGdiplus() {
	in := gdiplusStartupInput{Version: 1}
	r, _, _ := pGdiplusStartup.Call(uintptr(unsafe.Pointer(&a.gdipTok)), uintptr(unsafe.Pointer(&in)), 0)
	a.gdipOK = r == 0
}

func (a *App) shutdown() {
	clipCursor(nil)
	if a.gdipOK {
		pGdiplusShutdown.Call(a.gdipTok)
	}
}

func (a *App) startExercise() {
	if a.phase != phIdle {
		return
	}
	a.bannerLines, a.bannerRecord = nil, false
	a.heatHit, a.heatMiss, a.fx = nil, nil, nil
	a.warmIdx, a.warmRes = 0, nil
	a.curDur = a.store.Settings.Dur
	a.curMode = a.selMode
	if a.selMode == ModeWarmup {
		a.curDur = 0
		a.curMode = WarmupSeq[0]
	}
	a.phase = phCountdown
	a.cdStart = a.now()
	a.applyClip()
	a.centerCursor()
	a.redraw()
}

func (a *App) beginSession(now float64) {
	fr := a.fieldRect()
	f := Field{float64(fr.w), float64(fr.h)}
	a.sess = NewSession(a.curMode, f, baseRadius[a.store.Settings.Size]*a.sc, a.sc, time.Now().UnixNano())
	a.sess.SetDurMul(DurMuls[durIdx(a.curDur)])
	a.sess.Start(now)
	a.fx, a.hitT = nil, -10
	a.phase = phRun
	a.centerCursor()
}

func (a *App) endExercise() {
	a.phase = phIdle
	a.sess = nil
	clipCursor(nil)
	a.redraw()
}

func (a *App) abort(note string) {
	a.bannerLines, a.bannerRecord = []string{note}, false
	a.endExercise()
}

func (a *App) finishCurrent() {
	res := a.sess.Result()
	e := Entry{V: res.Value, Acc: res.Acc, T: time.Now().Unix(), Size: a.store.Settings.Size}
	rec := a.store.AddKey(StatKey(a.curMode, a.curDur), modeInfos[a.curMode].HigherBetter, e)
	a.store.MarkDay(time.Now())
	_ = a.store.Save()
	name := modeInfos[a.curMode].Name
	if a.selMode != ModeWarmup && timedMode(a.curMode) && a.curDur > 0 {
		name += fmt.Sprintf(" (%d с)", ModeSeconds(a.curMode, a.curDur))
	}
	if a.selMode != ModeWarmup {
		a.heatHit = append([]Pt(nil), a.sess.HitPoints()...)
		a.heatMiss = append([]Pt(nil), a.sess.MissPoints()...)
		a.heatF = a.sess.FieldSize()
	}
	line := fmt.Sprintf("%s: %s", name, FormatEntry(a.curMode, res.Value, res.Acc))
	if rec {
		line += "  — новый рекорд!"
		a.bannerRecord = true
	}
	if a.selMode == ModeWarmup {
		a.warmRes = append(a.warmRes, line)
		a.warmIdx++
		if a.warmIdx < len(WarmupSeq) {
			a.curMode = WarmupSeq[a.warmIdx]
			a.sess = nil
			a.phase = phCountdown
			a.cdStart = a.now()
			a.centerCursor()
			return
		}
		a.bannerLines = append([]string{"Разминка завершена"}, a.warmRes...)
	} else {
		a.bannerLines = []string{"Результат", line}
	}
	a.endExercise()
}

func (a *App) onTimer() {
	if a.phase == phIdle {
		return
	}
	now := a.now()
	if a.phase == phCountdown {
		if now-a.cdStart >= 3 {
			a.beginSession(now)
		}
	} else if a.sess != nil {
		if a.demo.on && a.phase == phRun {
			a.demoStep(now)
		}
		a.sess.Update(now, a.cursorField())
		if a.sess.Done() {
			a.finishCurrent()
			return
		}
	}
	a.redraw()
}
