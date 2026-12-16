package main

import (
	"math"
	"unsafe"
)

// ---------- отрисовка: примитивы ----------

func (a *App) brush(c uint32) uintptr {
	if b, ok := a.brushes[c]; ok {
		return b
	}
	b, _, _ := pCreateSolidBrush.Call(uintptr(c))
	a.brushes[c] = b
	return b
}

func (a *App) pen(c uint32, w int) uintptr {
	k := c | uint32(w)<<24
	if p, ok := a.pens[k]; ok {
		return p
	}
	p, _, _ := pCreatePen.Call(psSolid, uintptr(w), uintptr(c))
	a.pens[k] = p
	return p
}

func (a *App) fillRect(x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	pFillRect.Call(a.dc, uintptr(unsafe.Pointer(&r)), a.brush(c))
}

// roundRect: border == 0xFFFFFFFF — без рамки.
const noBorder = 0xFFFFFFFF

func (a *App) roundRect(x, y, w, h, rad int, fill, border uint32) {
	pSelectObject.Call(a.dc, a.brush(fill))
	if border == noBorder {
		np, _, _ := pGetStockObject.Call(nullPen)
		pSelectObject.Call(a.dc, np)
	} else {
		pSelectObject.Call(a.dc, a.pen(border, 1))
	}
	pRoundRect.Call(a.dc, uintptr(x), uintptr(y), uintptr(x+w+1), uintptr(y+h+1), uintptr(rad*2), uintptr(rad*2))
}

func (a *App) text(s string, x, y, w, h int, flags uint32, font int, col uint32) {
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	pSetBkMode.Call(a.dc, transparent)
	pSetTextColor.Call(a.dc, uintptr(col))
	pSelectObject.Call(a.dc, a.fonts[font])
	pDrawTextW.Call(a.dc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags|dtNoPrefix))
}

func (a *App) textHeight(s string, w, font int) int {
	r := rect{0, 0, int32(w), 0}
	pSelectObject.Call(a.dc, a.fonts[font])
	pDrawTextW.Call(a.dc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtCalcRect|dtWordBreak|dtNoPrefix)
	return int(r.Bottom)
}

func (a *App) line(x1, y1, x2, y2 int, c uint32, w int) {
	pSelectObject.Call(a.dc, a.pen(c, w))
	pMoveToEx.Call(a.dc, uintptr(x1), uintptr(y1), 0)
	pLineTo.Call(a.dc, uintptr(x2), uintptr(y2))
}

func lighten(c uint32, k float64) uint32 {
	r, g, b := float64(c&0xFF), float64((c>>8)&0xFF), float64((c>>16)&0xFF)
	f := func(v float64) uint32 { return uint32(v + (255-v)*k) }
	return rgb(f(r), f(g), f(b))
}

func (a *App) disc(cx, cy, r float64, c uint32) {
	if a.gp != 0 {
		var br uintptr
		argb := 0xFF000000 | (c&0xFF)<<16 | ((c>>8)&0xFF)<<8 | ((c >> 16) & 0xFF)
		pGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&br)))
		if br != 0 {
			pGdipFillEllipseI.Call(a.gp, br, uintptr(int32(math.Round(cx-r))), uintptr(int32(math.Round(cy-r))),
				uintptr(int32(math.Round(2*r))), uintptr(int32(math.Round(2*r))))
			pGdipDeleteBrush.Call(br)
			return
		}
	}
	np, _, _ := pGetStockObject.Call(nullPen)
	pSelectObject.Call(a.dc, np)
	pSelectObject.Call(a.dc, a.brush(c))
	pEllipse.Call(a.dc, uintptr(int32(cx-r)), uintptr(int32(cy-r)), uintptr(int32(cx+r)+1), uintptr(int32(cy+r)+1))
}

func (a *App) drawTarget(cx, cy, r float64, white bool) {
	col := targetColors[a.store.Settings.Color]
	if white {
		col = rgb(236, 239, 245)
	}
	a.disc(cx, cy, r, col)
	a.disc(cx, cy, r*0.64, darken(col, 0.4))
	a.disc(cx, cy, r*0.34, lighten(col, 0.2))
}

func darken(c uint32, k float64) uint32 {
	f := func(v uint32) uint32 { return uint32(float64(v) * (1 - k)) }
	return rgb(f(c&0xFF), f((c>>8)&0xFF), f((c>>16)&0xFF))
}

func (a *App) button(id, x, y, w, h int, label string, enabled bool) {
	fill := colAccent
	if !enabled {
		fill = colPanel2
	} else {
		a.regions = append(a.regions, region{x, y, w, h, id})
		if a.hot == id {
			fill = colAccentH
		}
	}
	a.roundRect(x, y, w, h, a.s(8), fill, noBorder)
	col := rgb(255, 255, 255)
	if !enabled {
		col = colMuted
	}
	a.text(label, x, y, w, h, dtCenter|dtVCenter|dtSingleLine, fBold, col)
}

// ---------- отрисовка: экраны ----------

func (a *App) paint(hdc uintptr) {
	var rc rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.Right), int(rc.Bottom)
	if w <= 0 || h <= 0 {
		return
	}
	a.cw, a.ch = w, h
	if a.memDC == 0 || a.bw != w || a.bh != h {
		if a.memDC != 0 {
			pSelectObject.Call(a.memDC, a.oldBmp)
			pDeleteObject.Call(a.bmp)
			pDeleteDC.Call(a.memDC)
		}
		a.memDC, _, _ = pCreateCompatibleDC.Call(hdc)
		a.bmp, _, _ = pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
		a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.bmp)
		a.bw, a.bh = w, h
	}
	a.dc = a.memDC
	a.regions = a.regions[:0]
	a.gp = 0
	if a.gdipOK {
		var g uintptr
		pGdipCreateFromHDC.Call(a.dc, uintptr(unsafe.Pointer(&g)))
		if g != 0 {
			pGdipSetSmoothingMode.Call(g, 4) // AntiAlias
			a.gp = g
		}
	}
	a.fillRect(0, 0, w, h, colBG)
	if a.phase == phIdle {
		a.drawSidebar(true)
		a.drawContent()
	} else {
		if !a.fs {
			a.drawSidebar(false)
		}
		a.drawField()
	}
	if a.gp != 0 {
		pGdipDeleteGraphics.Call(a.gp)
		a.gp = 0
	}
	pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), a.memDC, 0, 0, srcCopy)
}
