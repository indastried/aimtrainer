package main

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

// Демо-бот: программа, запущенная с ключом --demo, проходит упражнения сама плавными
// движениями. Нужен для записи аккуратной демонстрации (GIF для README).
// Ядро (think) не зависит от Windows и покрыто тестами; обёртка с курсором — в demo_windows.go.

// demoMissRate — доля намеренных промахов бота, чтобы на карте кликов были и красные точки.
const demoMissRate = 0.12

type demoBot struct {
	on      bool
	rng     *rand.Rand
	sess    *Session // сессия, для которой инициализирован бот
	pos     Pt       // «виртуальный» курсор в координатах поля (дробные)
	last    float64  // время прошлого шага
	click   float64  // время прошлого клика
	tgt     Pt       // цель, к которой идём
	off     Pt       // небольшой разброс прицеливания
	hasTgt  bool
	miss    bool    // следующий выстрел — намеренный промах (потом бот поправляется)
	greenAt float64 // когда экран стал зелёным (реакция)
}

func demoRequested() bool {
	for _, arg := range os.Args[1:] {
		if arg == "--demo" || arg == "-demo" {
			return true
		}
	}
	return false
}

func demoStorePath() string { return filepath.Join(os.TempDir(), "aimtrainer_demo.json") }

// reset готовит бота к новой сессии; cur — текущее положение курсора в поле.
func (d *demoBot) reset(s *Session, cur Pt, now float64) {
	if d.rng == nil {
		d.rng = rand.New(rand.NewSource(7))
	}
	d.sess, d.pos, d.last, d.click, d.hasTgt, d.miss, d.greenAt = s, cur, now, now, false, false, 0
}

// think двигает виртуальный курсор d.pos и сообщает, нужно ли сейчас кликнуть.
func (d *demoBot) think(now float64, v View, mode Mode) (click bool) {
	dt := clamp(now-d.last, 0, 0.05)
	d.last = now

	if mode == ModeReaction {
		if v.BG != BGGreen {
			d.greenAt = 0
			return false
		}
		if d.greenAt == 0 {
			d.greenAt = now
		}
		if now-d.greenAt > 0.24 {
			d.greenAt = 0
			d.click = now
			return true
		}
		return false
	}
	if len(v.Targets) == 0 {
		return false
	}

	// выбор цели: ближайшая к текущему положению; пока цель на месте — не переключаемся
	still := false
	for _, t := range v.Targets {
		if d.hasTgt && math.Abs(t.X-d.tgt.X) < 1 && math.Abs(t.Y-d.tgt.Y) < 1 {
			still = true
			break
		}
	}
	if mode == ModeTracking {
		d.tgt = Pt{v.Targets[0].X, v.Targets[0].Y}
		d.off, d.hasTgt = Pt{}, true
	} else if !still {
		best := v.Targets[0]
		for _, t := range v.Targets[1:] {
			if dist(d.pos, Pt{t.X, t.Y}) < dist(d.pos, Pt{best.X, best.Y}) {
				best = t
			}
		}
		d.tgt, d.hasTgt = Pt{best.X, best.Y}, true
		ang := d.rng.Float64() * 2 * math.Pi
		rr := best.R * 0.3 * d.rng.Float64()
		d.miss = d.rng.Float64() < demoMissRate
		if d.miss {
			rr = best.R * (1.25 + 0.5*d.rng.Float64()) // чуть мимо цели
		}
		d.off = Pt{math.Cos(ang) * rr, math.Sin(ang) * rr}
	}
	var r float64
	for _, t := range v.Targets {
		if math.Abs(t.X-d.tgt.X) < 1 && math.Abs(t.Y-d.tgt.Y) < 1 {
			r = t.R
		}
	}

	goal := Pt{d.tgt.X + d.off.X, d.tgt.Y + d.off.Y}
	rate := 10.0
	if mode == ModeTracking {
		rate = 22 // уверенно ведёт цель, небольшое отставание — как у живой руки
	}
	k := 1 - math.Exp(-dt*rate)
	d.pos.X += (goal.X - d.pos.X) * k
	d.pos.Y += (goal.Y - d.pos.Y) * k

	if mode == ModeTracking || r <= 0 || now-d.click <= 0.42 {
		return false
	}
	ready := dist(d.pos, d.tgt) < r*0.45
	if d.miss {
		ready = dist(d.pos, goal) < r*0.25
	}
	if !ready {
		return false
	}
	if d.miss { // промахнулся — подправляет прицел, следующим кликом попадёт
		d.miss = false
		ang := d.rng.Float64() * 2 * math.Pi
		d.off = Pt{math.Cos(ang) * r * 0.15, math.Sin(ang) * r * 0.15}
	}
	d.click = now
	return true
}
