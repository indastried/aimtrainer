package main

import "unsafe"

func (a *App) demoSetCursor(p Pt) {
	fr := a.fieldRect()
	pt := point{int32(float64(fr.x) + p.X), int32(float64(fr.y) + p.Y)}
	pClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&pt)))
	pSetCursorPos.Call(uintptr(pt.X), uintptr(pt.Y))
}

// demoStep вызывается из таймера перед обновлением сессии.
func (a *App) demoStep(now float64) {
	d := &a.demo
	if a.sess == nil {
		return
	}
	if d.sess != a.sess {
		d.reset(a.sess, a.cursorField(), now)
	}
	click := d.think(now, a.sess.View(now), a.curMode)
	if a.curMode != ModeReaction {
		a.demoSetCursor(d.pos)
	}
	if click {
		fr := a.fieldRect()
		a.onMouseDown(fr.x+int(d.pos.X), fr.y+int(d.pos.Y))
	}
}
