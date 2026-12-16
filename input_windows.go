package main

func (a *App) regionAt(x, y int) int {
	for _, r := range a.regions {
		if x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h {
			return r.id
		}
	}
	return -1
}

func (a *App) onMouseDown(x, y int) {
	switch {
	case a.phase == phRun && a.sess != nil:
		fr := a.fieldRect()
		if a.sess.Click(a.now(), Pt{float64(x - fr.x), float64(y - fr.y)}) {
			a.onHit()
			if a.store.Settings.Sound {
				playHit(a.store.Settings.SoundType)
			}
		}
		a.redraw()
	case a.phase == phIdle:
		if id := a.regionAt(x, y); id >= 0 {
			a.onClick(id)
		}
	}
}

// onHit запускает эффекты попадания: кольцо на цели и хитмаркер у прицела.
func (a *App) onHit() {
	now := a.now()
	a.hitT = now
	if a.curMode == ModeReaction || a.sess == nil {
		return
	}
	p, r := a.sess.LastHit()
	a.fx = append(a.fx, burst{p.X, p.Y, r, now})
	if len(a.fx) > 12 {
		a.fx = a.fx[len(a.fx)-12:]
	}
}

func (a *App) onMouseMove(x, y int) {
	if a.phase != phIdle {
		return
	}
	if h := a.regionAt(x, y); h != a.hot {
		a.hot = h
		a.redraw()
	}
}

func (a *App) onClick(id int) {
	st := &a.store.Settings
	switch {
	case id >= 0 && id < NumModes:
		a.selMode = Mode(id)
		a.bannerLines, a.bannerRecord = nil, false
	case id == idStart:
		a.startExercise()
		return
	case id >= idSize0 && id < idSize0+3:
		st.Size = id - idSize0
		_ = a.store.Save()
	case id >= idColor0 && id < idColor0+4:
		st.Color = id - idColor0
		_ = a.store.Save()
	case id == idSound:
		st.Sound = !st.Sound
		_ = a.store.Save()
	case id == idFull:
		a.toggleFullscreen()
		return
	case id >= idDur0 && id < idDur0+3:
		st.Dur = id - idDur0
		_ = a.store.Save()
	case id >= idCross0 && id < idCross0+4:
		st.Crosshair = id - idCross0
		_ = a.store.Save()
	case id >= idSnd0 && id < idSnd0+4:
		st.SoundType = id - idSnd0
		_ = a.store.Save()
		if st.Sound {
			playHit(st.SoundType) // предпрослушивание
		}
	case id == idReset:
		a.confirmReset()
	case id == idCrossTint:
		st.CrossTint = !st.CrossTint
		_ = a.store.Save()
	case id == idAuthor:
		openURL(authorURL)
		return
	}
	a.redraw()
}

func (a *App) onKey(vk uintptr, lp uintptr) {
	if lp&(1<<30) != 0 { // автоповтор
		return
	}
	switch vk {
	case vkEscape:
		if a.phase != phIdle {
			a.abort("Упражнение остановлено — результат не сохранён")
		}
	case vkSpace, vkReturn:
		if a.phase == phIdle {
			a.startExercise()
		}
	case vkR: // заново
		if a.phase != phIdle {
			a.endExercise()
			a.startExercise()
		}
	case vkF11:
		if a.phase == phIdle {
			a.toggleFullscreen()
		}
	case vkUp, vkDown:
		if a.phase == phIdle {
			m := int(a.selMode)
			if vk == vkUp {
				m = (m + NumModes - 1) % NumModes
			} else {
				m = (m + 1) % NumModes
			}
			a.selMode = Mode(m)
			a.bannerLines, a.bannerRecord = nil, false
			a.redraw()
		}
	}
}
