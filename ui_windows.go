package main

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"
)

func (a *App) drawSidebar(idle bool) {
	s := a.s
	w := a.sbW()
	a.fillRect(0, 0, w, a.ch, colPanel)
	a.fillRect(w-1, 0, 1, a.ch, colBorder)
	a.text("AimTrainer", s(20), s(16), w-s(40), s(34), dtLeft|dtSingleLine|dtVCenter, fTitle, colText)
	a.text("v1.2", s(20), s(50), w-s(40), s(18), dtLeft|dtSingleLine|dtVCenter, fSmall, colMuted)
	if !idle {
		a.text(modeInfos[a.curMode].Name, s(20), s(100), w-s(40), s(26), dtLeft|dtSingleLine, fSection, colText)
		hint := "Esc — остановить упражнение (результат не сохранится). R — начать заново."
		a.text(hint, s(20), s(132), w-s(40), a.textHeight(hint, w-s(40), fNorm)+s(4), dtWordBreak, fNorm, colMuted)
		return
	}
	y := s(76)
	for i := 0; i < NumModes; i++ {
		if i == int(ModeWarmup) {
			a.fillRect(s(20), y+s(2), w-s(40), 1, colBorder)
			y += s(8)
		}
		x, h := s(12), s(25)
		bw := w - s(24)
		a.regions = append(a.regions, region{x, y, bw, h, i})
		if a.selMode == Mode(i) {
			a.roundRect(x, y, bw, h, s(7), colPanel2, noBorder)
			a.fillRect(x, y+s(7), s(3), h-s(14), colAccent)
		} else if a.hot == i {
			a.roundRect(x, y, bw, h, s(7), rgb(33, 36, 46), noBorder)
		}
		col := colMuted
		font := fNorm
		if a.selMode == Mode(i) {
			col, font = colText, fBold
		}
		a.text(modeInfos[i].Name, x+s(16), y, bw-s(20), h, dtLeft|dtVCenter|dtSingleLine, font, col)
		y += s(27)
	}
	y += s(8)
	a.button(idStart, s(16), y, w-s(32), s(44), "Старт  ·  Пробел", true)
	y += s(44) + s(14)

	st := a.store.Settings
	a.text("ЦЕЛИ", s(20), y, w-s(40), s(16), dtLeft|dtSingleLine, fSmall, colMuted)
	y += s(18)
	a.segRow(y, idSize0, sizeNames, st.Size, true)
	y += s(26) + s(6)

	a.text("ЦВЕТ ЦЕЛЕЙ", s(20), y, w-s(40), s(16), dtLeft|dtSingleLine, fSmall, colMuted)
	y += s(18)
	for i := 0; i < 4; i++ {
		x := s(20) + i*s(40)
		a.regions = append(a.regions, region{x, y, s(32), s(32), idColor0 + i})
		cx, cy := float64(x+s(16)), float64(y+s(16))
		if st.Color == i {
			a.disc(cx, cy, float64(s(16)), rgb(236, 239, 245))
			a.disc(cx, cy, float64(s(13)), colPanel)
		}
		a.disc(cx, cy, float64(s(11)), targetColors[i])
	}
	y += s(32) + s(6)

	a.text("ВРЕМЯ РАУНДА", s(20), y, w-s(40), s(16), dtLeft|dtSingleLine, fSmall, colMuted)
	y += s(18)
	durLabels := [3]string{"—", "—", "—"}
	timed := timedMode(a.selMode)
	if timed {
		for i := range durLabels {
			durLabels[i] = fmt.Sprintf("%d с", ModeSeconds(a.selMode, i))
		}
	}
	a.segRow(y, idDur0, durLabels, st.Dur, timed)
	y += s(26) + s(6)

	a.text("ПРИЦЕЛ", s(20), y, w-s(40), s(16), dtLeft|dtSingleLine, fSmall, colMuted)
	y += s(18)
	a.segRowN(y, idCross0, crossNames[:], st.Crosshair, true)
	y += s(26) + s(6)
	a.checkbox(idCrossTint, y, "Прицел в цвет целей", st.CrossTint)
	y += s(26) + s(2)

	a.checkbox(idSound, y, "Звук попадания", st.Sound)
	y += s(24)
	a.segRowN(y, idSnd0, soundNames[:], st.SoundType, st.Sound)
	y += s(26) + s(6)
	a.checkbox(idFull, y, "На весь экран  ·  F11", st.Fullscreen)
	a.drawAuthor(s(20), a.ch-s(28), false)
}

// segRow — ряд из трёх сегментов-переключателей; enabled=false — серый и некликабельный.
func (a *App) segRow(y, id0 int, labels [3]string, sel int, enabled bool) {
	a.segRowN(y, id0, labels[:], sel, enabled)
}

// segRowN — то же для любого числа сегментов.
func (a *App) segRowN(y, id0 int, labels []string, sel int, enabled bool) {
	s := a.s
	n := len(labels)
	segW := (a.sbW() - s(32)) / n
	hgt := s(26)
	for i := 0; i < n; i++ {
		x := s(16) + i*segW
		fill := colPanel2
		col := colMuted
		if enabled {
			a.regions = append(a.regions, region{x, y, segW, hgt, id0 + i})
			if sel == i {
				fill, col = colAccent, rgb(255, 255, 255)
			} else if a.hot == id0+i {
				fill = rgb(48, 53, 66)
			}
		} else {
			col = rgb(80, 86, 102)
		}
		a.roundRect(x+s(1), y, segW-s(2), hgt, s(6), fill, noBorder)
		a.text(labels[i], x+s(1), y, segW-s(2), hgt, dtCenter|dtVCenter|dtSingleLine, fSmall, col)
	}
}

// ring — окружность без заливки.
func (a *App) ring(cx, cy, r float64, c uint32, w int) {
	pSelectObject.Call(a.dc, a.pen(c, w))
	nb, _, _ := pGetStockObject.Call(5) // NULL_BRUSH
	pSelectObject.Call(a.dc, nb)
	pEllipse.Call(a.dc, uintptr(int32(cx-r)), uintptr(int32(cy-r)), uintptr(int32(cx+r)), uintptr(int32(cy+r)))
}

// mixCol смешивает два цвета: k=0 — c1, k=1 — c2.
func mixCol(c1, c2 uint32, k float64) uint32 {
	if k < 0 {
		k = 0
	} else if k > 1 {
		k = 1
	}
	f := func(sh uint) uint32 {
		x, y := float64((c1>>sh)&0xFF), float64((c2>>sh)&0xFF)
		return uint32(x + (y-x)*k)
	}
	return rgb(f(0), f(8), f(16))
}

func (a *App) drawAuthor(x, y int, center bool) {
	s := a.s
	label := "автор: " + authorName
	tw := a.textWidth(label, fSmall)
	if center {
		x = (a.cw - tw) / 2
	}
	// «автор:» — обычный текст, кликабельна только сама ссылка
	uw := a.textWidth(authorName, fSmall)
	ux := x + tw - uw
	a.text("автор:", x, y, ux-x, s(18), dtLeft|dtVCenter|dtSingleLine, fSmall, colMuted)
	a.regions = append(a.regions, region{ux - s(4), y - s(2), uw + s(8), s(22), idAuthor})
	col := colMuted
	if a.hot == idAuthor {
		col = colAccentH
	}
	a.text(authorName, ux, y, uw+s(4), s(18), dtLeft|dtVCenter|dtSingleLine, fSmall, col)
	if a.hot == idAuthor {
		a.fillRect(ux, y+s(17), uw, 1, col)
	}
}

func (a *App) textWidth(str string, font int) int {
	r := rect{}
	pSelectObject.Call(a.dc, a.fonts[font])
	pDrawTextW.Call(a.dc, uintptr(unsafe.Pointer(u16(str))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtCalcRect|dtSingleLine|dtNoPrefix)
	return int(r.Right)
}

func (a *App) checkbox(id, y int, label string, on bool) {
	s := a.s
	x := s(20)
	a.regions = append(a.regions, region{s(12), y - s(3), a.sbW() - s(24), s(26), id})
	bs := s(18)
	if on {
		a.roundRect(x, y, bs, bs, s(4), colAccent, noBorder)
		a.line(x+s(4), y+s(9), x+s(8), y+s(13), rgb(255, 255, 255), 2)
		a.line(x+s(8), y+s(13), x+s(14), y+s(5), rgb(255, 255, 255), 2)
	} else {
		a.roundRect(x, y, bs, bs, s(4), colPanel2, colBorder)
	}
	a.text(label, x+s(28), y-s(2), a.sbW()-s(70), s(22), dtLeft|dtVCenter|dtSingleLine, fNorm, colText)
}

func (a *App) drawContent() {
	s := a.s
	x0 := a.sbW()
	pad := s(32)
	x := x0 + pad
	w := a.cw - x0 - 2*pad
	y := s(24)
	info := modeInfos[a.selMode]
	a.text(info.Name, x, y, w, s(40), dtLeft|dtVCenter|dtSingleLine, fTitle, colText)
	now := time.Now()
	if n := a.store.Streak(now); n > 0 {
		txt, col := fmt.Sprintf("Серия: %d дн.", n), colGood
		if !a.store.TrainedToday(now) {
			txt, col = txt+" · сегодня ещё нет", colMuted
		}
		a.text(txt, x, y, w, s(40), dtRight|dtVCenter|dtSingleLine, fNorm, col)
	} else {
		a.text("Серия: потренируйтесь сегодня", x, y, w, s(40), dtRight|dtVCenter|dtSingleLine, fNorm, colMuted)
	}
	y += s(44)
	h := a.textHeight(info.Desc, w, fNorm)
	a.text(info.Desc, x, y, w, h, dtWordBreak, fNorm, colMuted)
	y += h + s(16)

	if len(a.bannerLines) > 0 {
		lh := s(24)
		bh := s(20) + len(a.bannerLines)*lh
		edge := colAccent
		if a.bannerRecord {
			edge = colGood
		}
		// карта кликов справа в плашке результата
		heat := len(a.heatHit)+len(a.heatMiss) > 0 && a.heatF.W > 0 && a.heatF.H > 0
		textW := w - s(30)
		var thW, thH int
		if heat {
			thH = s(96)
			if bh < thH+s(20) {
				bh = thH + s(20)
			}
			thW = int(float64(thH) * a.heatF.W / a.heatF.H)
			if thW > w/3 {
				thW = w / 3
				thH = int(float64(thW) * a.heatF.H / a.heatF.W)
			}
			textW = w - s(30) - thW - s(14)
		}
		a.roundRect(x, y, w, bh, s(10), colPanel, colBorder)
		a.fillRect(x, y+s(8), s(3), bh-s(16), edge)
		if heat {
			a.drawHeat(x+w-thW-s(14), y+(bh-thH)/2, thW, thH)
			a.text("зелёные — попадания, красные — промахи", x+s(18), y+bh-s(28), textW, s(18), dtLeft|dtVCenter|dtSingleLine, fSmall, colMuted)
		}
		for i, ln := range a.bannerLines {
			col, font := colText, fNorm
			if strings.Contains(ln, "рекорд") {
				col = colGood
			}
			if i == 0 && len(a.bannerLines) > 1 {
				col, font = colMuted, fSmall
			}
			a.text(ln, x+s(18), y+s(10)+i*lh, textW, lh, dtLeft|dtVCenter|dtSingleLine, font, col)
		}
		y += bh + s(16)
	}

	if a.selMode == ModeWarmup {
		a.drawWarmupInfo(x, y, w)
	} else {
		a.drawStats(x, y, w)
	}
}

func (a *App) drawWarmupInfo(x, y, w int) {
	s := a.s
	gap := s(14)
	cw := (w - gap) / 2
	ch := s(86)
	for i, m := range WarmupSeq {
		cx := x + (i%2)*(cw+gap)
		cy := y + (i/2)*(ch+gap)
		a.roundRect(cx, cy, cw, ch, s(10), colPanel, colBorder)
		a.text(fmt.Sprintf("%d. %s", i+1, modeInfos[m].Name), cx+s(16), cy+s(10), cw-s(32), s(24), dtLeft|dtVCenter|dtSingleLine, fSection, colText)
		rec, ok := a.store.Records[modeInfos[m].ID]
		val := "рекорда пока нет"
		col := colMuted
		if ok {
			val = "Рекорд: " + FormatEntry(m, rec.V, rec.Acc)
			col = colText
		}
		a.text(val, cx+s(16), cy+s(42), cw-s(32), s(24), dtLeft|dtVCenter|dtSingleLine, fNorm, col)
	}
	a.resetButton(x+w-s(88), y+2*(ch+gap), s(88), s(26))
}

// resetKeys — ключи рекордов и истории, которые сбрасывает кнопка «Сброс» на текущем экране.
func (a *App) resetKeys() []string {
	if a.selMode == ModeWarmup {
		keys := make([]string, 0, len(WarmupSeq))
		for _, m := range WarmupSeq {
			keys = append(keys, StatKey(m, 0))
		}
		return keys
	}
	return []string{StatKey(a.selMode, a.store.Settings.Dur)}
}

// resetButton — небольшая кнопка «Сброс» (красная при наведении).
func (a *App) resetButton(x, y, w, h int) {
	s := a.s
	a.regions = append(a.regions, region{x, y, w, h, idReset})
	fill, col := colPanel2, colMuted
	if a.hot == idReset {
		fill, col = rgb(80, 36, 42), colBad
	}
	a.roundRect(x, y, w, h, s(6), fill, colBorder)
	a.text("Сброс", x, y, w, h, dtCenter|dtVCenter|dtSingleLine, fSmall, col)
}

// confirmReset спрашивает подтверждение и стирает рекорд и историю текущего экрана.
func (a *App) confirmReset() {
	var what string
	if a.selMode == ModeWarmup {
		what = "рекорды и историю четырёх упражнений разминки (Гридшот, Флики, Трекинг, Микро)"
	} else {
		name := modeInfos[a.selMode].Name
		if timedMode(a.selMode) {
			name += fmt.Sprintf(" (%d с)", ModeSeconds(a.selMode, a.store.Settings.Dur))
		}
		what = "рекорд и историю: " + name
	}
	const mbYesNo, mbIconQuestion, mbDefNo = 0x4, 0x20, 0x100
	r := msgBoxAsk(a.hwnd, "AimTrainer", "Сбросить "+what+"?\n\nЭто нельзя отменить. Серия дней не изменится.", mbYesNo|mbIconQuestion|mbDefNo)
	if r != 6 { // IDYES
		return
	}
	a.store.ResetKeys(a.resetKeys()...)
	_ = a.store.Save()
	a.bannerLines, a.bannerRecord = nil, false
	a.heatHit, a.heatMiss = nil, nil
}

func fmtDate(t int64) string { return time.Unix(t, 0).Format("02.01.2006") }
func fmtDT(t int64) string   { return time.Unix(t, 0).Format("02.01 15:04") }

func (a *App) drawStats(x, y, w int) {
	s := a.s
	m := a.selMode
	info := modeInfos[m]
	key := StatKey(m, a.store.Settings.Dur)
	hist := a.store.History[key]
	rec, hasRec := a.store.Records[key]

	gap := s(14)
	cw := (w - gap) / 2
	chh := s(78)
	card := func(cx int, title, val, sub string) {
		a.roundRect(cx, y, cw, chh, s(10), colPanel, colBorder)
		a.text(title, cx+s(16), y+s(10), cw-s(32), s(16), dtLeft|dtSingleLine, fSmall, colMuted)
		a.text(val, cx+s(16), y+s(28), cw-s(32), s(30), dtLeft|dtVCenter|dtSingleLine, fBig, colText)
		a.text(sub, cx+s(16), y+s(56), cw-s(32), s(18), dtLeft|dtSingleLine, fSmall, colMuted)
	}
	recVal, recSub := "—", "пока нет попыток"
	if hasRec {
		recVal = FormatEntry(m, rec.V, rec.Acc)
		recSub = fmtDate(rec.T) + " · цели: " + sizeNames[clampInt(rec.Size, 0, 2)]
	}
	lastVal, lastSub := "—", ""
	if n := len(hist); n > 0 {
		e := hist[n-1]
		lastVal = FormatEntry(m, e.V, e.Acc)
		lastSub = fmtDT(e.T) + " · цели: " + sizeNames[clampInt(e.Size, 0, 2)]
	}
	card(x, "РЕКОРД", recVal, recSub)
	card(x+cw+gap, "ПОСЛЕДНЯЯ ПОПЫТКА", lastVal, lastSub)
	y += chh + s(22)

	listW := w * 46 / 100
	chartX := x + listW + gap
	chartW := w - listW - gap
	listTitle := "Последние попытки"
	if timedMode(m) {
		listTitle += fmt.Sprintf(" · %d с", ModeSeconds(m, a.store.Settings.Dur))
	}
	a.text(listTitle, x, y, listW, s(22), dtLeft|dtVCenter|dtSingleLine, fSection, colText)
	hint := "больше = лучше"
	if !info.HigherBetter {
		hint = "меньше = лучше"
	}
	a.text("График · "+hint, chartX, y, chartW-s(96), s(22), dtLeft|dtVCenter|dtSingleLine, fSection, colText)
	a.resetButton(chartX+chartW-s(88), y-s(1), s(88), s(24))
	y += s(30)

	rowH := s(24)
	listH := rowH * historyMax
	a.roundRect(x, y, listW, listH+s(8), s(10), colPanel, colBorder)
	if len(hist) == 0 {
		a.text("Пока нет попыток. Нажмите «Старт».", x+s(16), y+s(10), listW-s(32), s(24), dtLeft|dtVCenter|dtSingleLine, fNorm, colMuted)
	}
	for i := 0; i < len(hist); i++ {
		e := hist[len(hist)-1-i]
		ry := y + s(4) + i*rowH
		num := len(hist) - i
		valCol := colText
		if hasRec && e.V == rec.V && e.T == rec.T {
			valCol = colGood
		}
		a.text(fmt.Sprintf("%d", num), x+s(14), ry, s(28), rowH, dtLeft|dtVCenter|dtSingleLine, fSmall, colMuted)
		a.text(FormatEntry(m, e.V, e.Acc), x+s(44), ry, listW-s(44)-s(110), rowH, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis, fNorm, valCol)
		a.text(fmtDT(e.T), x+listW-s(124), ry, s(112), rowH, dtRight|dtVCenter|dtSingleLine, fSmall, colMuted)
	}

	// среднее и динамика — под списком
	vals := make([]float64, len(hist))
	for i, e := range hist {
		vals[i] = e.V
	}
	sy := y + listH + s(8) + s(12)
	if len(vals) > 0 {
		a.text("Среднее: "+FormatAvg(m, Mean(vals)), x, sy, listW, s(22), dtLeft|dtVCenter|dtSingleLine, fBold, colText)
	}
	tr := ComputeTrend(vals, info.HigherBetter)
	var tt string
	tc := colMuted
	switch {
	case !tr.OK:
		tt = "Нужно хотя бы 2 попытки, чтобы увидеть динамику."
	default:
		p := math.Abs(tr.Percent)
		var last, first string
		switch tr.K {
		case 1:
			last, first = "Последняя попытка", "первой"
		default:
			last, first = fmt.Sprintf("Последние %d попытки", tr.K), fmt.Sprintf("первых %d", tr.K)
		}
		switch {
		case p < 0.5:
			tt = fmt.Sprintf("%s на уровне %s", last, first)
		case tr.Percent > 0:
			tt, tc = fmt.Sprintf("%s на %.0f%% лучше %s", last, p, first), colGood
		default:
			tt, tc = fmt.Sprintf("%s на %.0f%% хуже %s", last, p, first), colBad
		}
	}
	a.text(tt, x, sy+s(24), listW, s(44), dtWordBreak, fNorm, tc)

	a.drawChart(chartX, y, chartW, listH+s(8), vals, m)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (a *App) drawChart(x, y, w, h int, vals []float64, m Mode) {
	s := a.s
	a.roundRect(x, y, w, h, s(10), colPanel, colBorder)
	if len(vals) == 0 {
		a.text("Данные появятся после первой попытки", x+s(16), y+s(10), w-s(32), s(24), dtLeft|dtVCenter|dtSingleLine, fNorm, colMuted)
		return
	}
	lo, hi := vals[0], vals[0]
	for _, v := range vals {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if hi-lo < 1e-9 {
		d := math.Max(math.Abs(hi)*0.1, 1)
		lo, hi = lo-d, hi+d
	} else {
		d := (hi - lo) * 0.12
		lo, hi = lo-d, hi+d
	}
	left, right := x+s(62), x+w-s(18)
	top, bottom := y+s(20), y+h-s(20)
	for i := 0; i < 3; i++ {
		gy := top + (bottom-top)*i/2
		a.fillRect(left, gy, right-left, 1, colBorder)
		v := hi - (hi-lo)*float64(i)/2
		a.text(FormatAvg(m, v), x+s(6), gy-s(9), s(52), s(18), dtRight|dtVCenter|dtSingleLine, fSmall, colMuted)
	}
	pts := make([]point, len(vals))
	for i, v := range vals {
		px := (left + right) / 2
		if len(vals) > 1 {
			px = left + (right-left)*i/(len(vals)-1)
		}
		py := bottom - int(float64(bottom-top)*(v-lo)/(hi-lo))
		pts[i] = point{int32(px), int32(py)}
	}
	if len(pts) >= 2 {
		pSelectObject.Call(a.dc, a.pen(colAccent, 2))
		pPolyline.Call(a.dc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	}
	for i, p := range pts {
		r := float64(s(4))
		col := colAccent
		if i == len(pts)-1 {
			r, col = float64(s(6)), rgb(236, 239, 245)
		}
		a.disc(float64(p.X), float64(p.Y), r, col)
	}
}

// drawHeat — миниатюра поля с точками кликов: зелёные — попадания, красные — промахи.
func (a *App) drawHeat(x, y, tw, th int) {
	s := a.s
	a.fillRect(x-1, y-1, tw+2, th+2, colBorder)
	a.fillRect(x, y, tw, th, colField)
	if a.heatF.W <= 0 || a.heatF.H <= 0 {
		return
	}
	kx, ky := float64(tw)/a.heatF.W, float64(th)/a.heatF.H
	plot := func(pts []Pt, r int, c uint32) {
		if len(pts) > 400 {
			pts = pts[len(pts)-400:]
		}
		for _, p := range pts {
			px, py := clamp(p.X*kx, 0, float64(tw)), clamp(p.Y*ky, 0, float64(th))
			a.disc(float64(x)+px, float64(y)+py, float64(r), c)
		}
	}
	plot(a.heatHit, s(2), colGood)
	plot(a.heatMiss, s(3), colBad)
}

func (a *App) drawField() {
	s := a.s
	fr := a.fieldRect()
	if a.phase == phCountdown {
		a.fillRect(fr.x, fr.y, fr.w, fr.h, colField)
		n := 3 - int(a.now()-a.cdStart)
		if n < 1 {
			n = 1
		}
		cy := fr.y + fr.h/2
		a.text(fmt.Sprintf("%d", n), fr.x, cy-s(110), fr.w, s(160), dtCenter|dtVCenter|dtSingleLine, fHuge, colAccent)
		title := modeInfos[a.curMode].Name
		if a.selMode == ModeWarmup {
			title = fmt.Sprintf("Разминка %d/%d — %s", a.warmIdx+1, len(WarmupSeq), title)
		}
		a.text(title, fr.x, cy+s(60), fr.w, s(34), dtCenter|dtVCenter|dtSingleLine, fTitle, colText)
		a.text("Приготовьтесь · Esc — остановить · R — заново", fr.x, cy+s(100), fr.w, s(24), dtCenter|dtVCenter|dtSingleLine, fNorm, colMuted)
		a.drawCrosshair(fr)
		return
	}
	if a.sess == nil {
		a.fillRect(fr.x, fr.y, fr.w, fr.h, colField)
		a.drawCrosshair(fr)
		return
	}
	v := a.sess.View(a.now())
	bg := colField
	switch v.BG {
	case BGRed:
		bg = colRed
	case BGGreen:
		bg = colGreen
	case BGAmber:
		bg = colAmber
	}
	a.fillRect(fr.x, fr.y, fr.w, fr.h, bg)
	if v.HasGuide {
		a.fillRect(fr.x, fr.y+int(v.GuideY), fr.w, 1, rgb(40, 44, 56))
	}
	for _, t := range v.Targets {
		a.drawTarget(float64(fr.x)+t.X, float64(fr.y)+t.Y, t.R, t.White)
	}
	now := a.now()
	live := a.fx[:0]
	for _, b := range a.fx {
		k := (now - b.t) / 0.28
		if k >= 1 {
			continue
		}
		live = append(live, b)
		a.ring(float64(fr.x)+b.x, float64(fr.y)+b.y, b.r*(0.8+0.9*k), mixCol(targetColors[a.store.Settings.Color], bg, math.Floor(k*8)/8), s(3))
	}
	a.fx = live
	if v.Center != "" {
		cy := fr.y + fr.h/2
		a.text(v.Center, fr.x, cy-s(50), fr.w, s(80), dtCenter|dtVCenter|dtSingleLine, fCenter, rgb(255, 255, 255))
		if v.Sub != "" {
			a.text(v.Sub, fr.x, cy+s(40), fr.w, s(30), dtCenter|dtVCenter|dtSingleLine, fSection, rgb(255, 255, 255))
		}
	}
	// HUD
	hud := colMuted
	if v.BG != BGNormal {
		hud = rgb(255, 255, 255)
	}
	a.text(v.Left, fr.x+s(18), fr.y+s(14), fr.w/2, s(24), dtLeft|dtVCenter|dtSingleLine, fBold, hud)
	a.text(v.Right, fr.x+fr.w/2-s(18), fr.y+s(14), fr.w/2, s(24), dtRight|dtVCenter|dtSingleLine, fBold, hud)
	a.fillRect(fr.x, fr.y, int(float64(fr.w)*v.Progress), s(3), colAccent)
	a.drawCrosshair(fr)
}

// drawCrosshair — прицел вместо системного курсора (вид выбирается в настройках),
// с тёмной обводкой, чтобы был виден на любом фоне. При попадании — хитмаркер.
func (a *App) drawCrosshair(fr frect) {
	s := a.s
	p := a.cursorField()
	cx, cy := fr.x+int(p.X), fr.y+int(p.Y)
	fx, fy := float64(cx), float64(cy)
	now := a.now()
	tint := a.store.Settings.CrossTint
	fg := rgb(255, 255, 255)
	if tint {
		fg = targetColors[a.store.Settings.Color]
	}
	if now-a.hitT < 0.12 { // вспышка прицела при попадании
		if tint {
			fg = lighten(targetColors[a.store.Settings.Color], 0.6)
		} else {
			fg = rgb(120, 255, 160)
		}
	}
	dark := rgb(10, 10, 12)
	switch a.store.Settings.Crosshair {
	case 3: // курсор: его рисует сама Windows, здесь ничего не рисуем
	case 1: // точка
		a.disc(fx, fy, float64(s(4)), dark)
		a.disc(fx, fy, float64(s(3)), fg)
	case 2: // кольцо
		a.ring(fx, fy, float64(s(9)), dark, 4)
		a.ring(fx, fy, float64(s(9)), fg, 2)
		a.disc(fx, fy, float64(s(2)), rgb(255, 70, 70))
	default: // крест
		gap, arm := s(4), s(11)
		for pass := 0; pass < 2; pass++ {
			col, lw := dark, 4
			if pass == 1 {
				col, lw = fg, 2
			}
			a.line(cx-gap-arm, cy, cx-gap, cy, col, lw)
			a.line(cx+gap, cy, cx+gap+arm, cy, col, lw)
			a.line(cx, cy-gap-arm, cx, cy-gap, col, lw)
			a.line(cx, cy+gap, cx, cy+gap+arm, col, lw)
		}
		a.disc(fx, fy, float64(s(2)), rgb(255, 70, 70))
	}
	if now-a.hitT < 0.14 { // хитмаркер
		d1, d2 := s(7), s(14)
		for pass := 0; pass < 2; pass++ {
			col, lw := dark, 4
			if pass == 1 {
				col, lw = rgb(255, 255, 255), 2
			}
			a.line(cx-d1, cy-d1, cx-d2, cy-d2, col, lw)
			a.line(cx+d1, cy-d1, cx+d2, cy-d2, col, lw)
			a.line(cx-d1, cy+d1, cx-d2, cy+d2, col, lw)
			a.line(cx+d1, cy+d1, cx+d2, cy+d2, col, lw)
		}
	}
}
