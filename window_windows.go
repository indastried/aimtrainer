package main

import (
	"fmt"
	"unsafe"
)

// ---------- сообщения ----------

func (a *App) redraw() {
	pInvalidateRect.Call(a.hwnd, 0, 0)
	pUpdateWindow.Call(a.hwnd)
}

func (a *App) fieldRect() frect {
	if a.fs && a.phase != phIdle {
		return frect{0, 0, a.cw, a.ch}
	}
	x := a.sbW()
	return frect{x, 0, a.cw - x, a.ch}
}

func (a *App) applyClip() {
	fr := a.fieldRect()
	tl := point{int32(fr.x), int32(fr.y)}
	br := point{int32(fr.x + fr.w), int32(fr.y + fr.h)}
	pClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&tl)))
	pClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&br)))
	rc := rect{tl.X, tl.Y, br.X, br.Y}
	clipCursor(&rc)
}

func (a *App) centerCursor() {
	fr := a.fieldRect()
	p := point{int32(fr.x + fr.w/2), int32(fr.y + fr.h/2)}
	pClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&p)))
	pSetCursorPos.Call(uintptr(p.X), uintptr(p.Y))
}

func (a *App) cursorField() Pt {
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pScreenToClient.Call(a.hwnd, uintptr(unsafe.Pointer(&p)))
	fr := a.fieldRect()
	return Pt{float64(int(p.X) - fr.x), float64(int(p.Y) - fr.y)}
}

func (a *App) enterFullscreen() {
	if a.fs {
		return
	}
	z, _, _ := pIsZoomed.Call(a.hwnd)
	a.fsZoomed = z != 0
	if a.fsZoomed {
		pShowWindow.Call(a.hwnd, swRestore)
	}
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&a.fsRect)))
	idx := int32(-16) // GWL_STYLE
	st, _, _ := pGetWindowLongPtrW.Call(a.hwnd, uintptr(idx))
	a.fsStyle = st
	mon, _, _ := pMonitorFromWindow.Call(a.hwnd, monitorDefaultToNearest)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	a.fsMon = mi.Monitor
	pSetWindowLongPtrW.Call(a.hwnd, uintptr(idx), uintptr(wsPopup|wsVisible))
	a.fs = true
	pSetWindowPos.Call(a.hwnd, 0, uintptr(mi.Monitor.Left), uintptr(mi.Monitor.Top),
		uintptr(mi.Monitor.Right-mi.Monitor.Left), uintptr(mi.Monitor.Bottom-mi.Monitor.Top),
		swpNoZOrder|swpFrameChanged|swpShowWindow)
	a.syncClientSize()
	a.redraw()
}

// toggleFullscreen переключает полноэкранный режим и запоминает выбор.
func (a *App) toggleFullscreen() {
	st := &a.store.Settings
	st.Fullscreen = !st.Fullscreen
	_ = a.store.Save()
	if st.Fullscreen {
		a.enterFullscreen()
	} else {
		a.leaveFullscreen()
	}
	a.redraw()
}

func (a *App) leaveFullscreen() {
	if !a.fs {
		return
	}
	a.fs = false
	idx := int32(-16)
	pSetWindowLongPtrW.Call(a.hwnd, uintptr(idx), a.fsStyle)
	r := a.fsRect
	pSetWindowPos.Call(a.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		swpNoZOrder|swpFrameChanged|swpShowWindow)
	if a.fsZoomed {
		pShowWindow.Call(a.hwnd, swMaximize)
	}
	a.syncClientSize()
	a.redraw()
}

func (a *App) syncClientSize() {
	var rc rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&rc)))
	a.cw, a.ch = int(rc.Right), int(rc.Bottom)
}

func defProc(hwnd, m, wp, lp uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}

func wndProc(hwnd, m, wp, lp uintptr) (ret uintptr) {
	defer func() {
		if r := recover(); r != nil {
			clipCursor(nil)
			if !panicShown {
				panicShown = true
				msgBox("AimTrainer", fmt.Sprint("Внутренняя ошибка: ", r), 0x10)
			}
			ret = defProc(hwnd, m, wp, lp)
		}
	}()
	a := app
	if a == nil {
		return defProc(hwnd, m, wp, lp)
	}
	switch m {
	case wmCreate:
		a.hwnd = hwnd
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		a.paint(hdc)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmSize:
		a.cw, a.ch = loWord(lp), hiWord(lp)
		if a.phase != phIdle {
			a.applyClip()
		}
	case wmMove:
		if a.phase != phIdle {
			a.applyClip()
		}
	case wmGetMinMaxInfo:
		mm := (*minMaxInfo)(*(*unsafe.Pointer)(unsafe.Pointer(&lp))) // lp — указатель, пришедший из Windows
		if a.fs {
			mw, mh := a.fsMon.Right-a.fsMon.Left, a.fsMon.Bottom-a.fsMon.Top
			mm.MinTrackSize = point{}
			mm.MaxSize = point{mw, mh}
			mm.MaxTrackSize = point{mw, mh}
			mm.MaxPosition = point{a.fsMon.Left, a.fsMon.Top}
			return 0
		}
		mm.MinTrackSize = point{int32(a.minW), int32(a.minH)}
		return 0
	case wmActivate:
		if wp&0xFFFF == 0 && a.phase != phIdle {
			a.abort("Окно потеряло фокус — результат не сохранён")
		}
	case wmSetCursor:
		// в упражнении системный курсор скрыт — вместо него рисуется прицел
		if a.phase != phIdle && loWord(lp) == 1 && a.store.Settings.Crosshair != 3 { // HTCLIENT
			pSetCursor.Call(0)
			return 1
		}
	case wmTimer:
		a.onTimer()
		return 0
	case wmMouseMove:
		a.onMouseMove(loWord(lp), hiWord(lp))
		return 0
	case wmLButtonDown:
		a.onMouseDown(loWord(lp), hiWord(lp))
		return 0
	case wmKeyDown:
		a.onKey(wp, lp)
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, 1)
		a.shutdown()
		pPostQuitMessage.Call(0)
		return 0
	}
	return defProc(hwnd, m, wp, lp)
}
