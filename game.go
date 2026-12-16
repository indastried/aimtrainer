package main

import (
	"fmt"
	"math"
	"math/rand"
)

// Mode — упражнение в списке слева.
type Mode int

const (
	ModeGridshot Mode = iota
	ModeFlick
	ModeTracking
	ModeMicro
	ModeReaction
	ModeHeadline
	ModeWarmup
)

const NumModes = 7

type ModeInfo struct {
	ID           string
	Name         string
	Desc         string
	HigherBetter bool
}

var modeInfos = [NumModes]ModeInfo{
	ModeGridshot: {"gridshot", "Гридшот",
		"Три цели на сетке 3×3, сбили одну — появилась новая. Время раунда выбирается слева (30/60/120 с). Результат: число попаданий, плюс точность.", true},
	ModeFlick: {"flick", "Флики",
		"25 целей по одной в случайных местах. Результат: среднее время от появления цели до попадания (меньше = лучше).", false},
	ModeTracking: {"tracking", "Трекинг",
		"Цель двигается, кликать не нужно: держите курсор на ней. Цель белеет, пока вы на ней. Результат: % времени на цели.", true},
	ModeMicro: {"micro", "Микро",
		"Маленькие цели рядом с предыдущей. Время раунда выбирается слева (30/60/120 с). Учит мелким движениям для доводки.", true},
	ModeReaction: {"reaction", "Реакция",
		"Экран красный, ждите. Стал зелёным — кликайте. 5 попыток, результат: среднее время реакции. Клик раньше времени не засчитывается, попытка повторяется.", false},
	ModeHeadline: {"headline", "Линия голов",
		"30 маленьких целей по одной, все на одной высоте, как головы на уровне прицела. Тренирует горизонтальные флики без лишнего движения вверх-вниз. Результат: среднее время до попадания (меньше = лучше).", false},
	ModeWarmup: {"warmup", "Разминка",
		"Гридшот, Флики, Трекинг и Микро подряд, около двух минут. Результаты каждого упражнения попадают в его историю.", true},
}

// WarmupSeq — состав разминки.
var WarmupSeq = []Mode{ModeGridshot, ModeFlick, ModeTracking, ModeMicro}

// DurMuls — множители длительности раунда (30/60/120 с у гридшота и микро, 20/40/80 с у трекинга).
var DurMuls = [3]float64{1, 2, 4}

func durIdx(d int) int {
	if d < 0 {
		return 0
	}
	if d > 2 {
		return 2
	}
	return d
}

func timedMode(m Mode) bool {
	return m == ModeGridshot || m == ModeMicro || m == ModeTracking
}

func baseDur(m Mode) float64 {
	switch m {
	case ModeGridshot:
		return gridDur
	case ModeMicro:
		return microDur
	case ModeTracking:
		return trackDur
	}
	return 0
}

// ModeSeconds — длительность раунда в секундах (0 для упражнений без таймера).
func ModeSeconds(m Mode, dur int) int {
	return int(math.Round(baseDur(m) * DurMuls[durIdx(dur)]))
}

// StatKey — ключ рекордов и истории: для разной длительности раунда они раздельные.
func StatKey(m Mode, dur int) string {
	id := modeInfos[m].ID
	d := durIdx(dur)
	if !timedMode(m) || d == 0 {
		return id
	}
	return fmt.Sprintf("%s@x%d", id, int(DurMuls[d]))
}

const (
	gridDur  = 30.0
	microDur = 30.0
	trackDur = 20.0
	flickN   = 25
	headN    = 30
	reactN   = 5
)

// FormatValue — одно значение результата.
func FormatValue(m Mode, v float64) string {
	switch m {
	case ModeTracking:
		return fmt.Sprintf("%.1f%%", v)
	case ModeGridshot, ModeMicro:
		return fmt.Sprintf("%d", int(math.Round(v)))
	}
	return fmt.Sprintf("%d мс", int(math.Round(v)))
}

// FormatAvg — среднее (для режимов с попаданиями показываем десятые).
func FormatAvg(m Mode, v float64) string {
	if m == ModeGridshot || m == ModeMicro {
		return fmt.Sprintf("%.1f", v)
	}
	return FormatValue(m, v)
}

// FormatEntry — результат вместе с точностью, если она есть.
func FormatEntry(m Mode, v, acc float64) string {
	s := FormatValue(m, v)
	if (m == ModeGridshot || m == ModeMicro) && acc >= 0 {
		s += fmt.Sprintf(" · точность %d%%", int(math.Round(acc)))
	}
	return s
}

// ---------- сессия упражнения ----------

type Pt struct{ X, Y float64 }
type Field struct{ W, H float64 }

type Target struct {
	X, Y, R float64
	White   bool
}

type BG int

const (
	BGNormal BG = iota
	BGRed
	BGGreen
	BGAmber
)

// View — что рисовать в поле.
type View struct {
	BG       BG
	Targets  []Target
	GuideY   float64
	HasGuide bool
	Center   string
	Sub      string
	Left     string
	Right    string
	Progress float64
}

type Result struct {
	Mode   Mode
	Value  float64
	Acc    float64 // -1, если не применимо
	Hits   int
	Misses int
}

type Session struct {
	Mode  Mode
	f     Field
	baseR float64
	sc    float64
	rng   *rand.Rand

	t0, lastT float64
	elapsed   float64
	done      bool
	hits      int
	misses    int
	mul       float64 // множитель длительности раунда

	// где были попадания и промахи (для карты после раунда)
	hitPts, missPts []Pt
	lastHitPos      Pt
	lastHitR        float64

	// гридшот
	cells []int

	// флики / микро / линия голов
	cur    Target
	hasCur bool
	spawnT float64
	sumRT  float64
	prev   Pt
	n      int

	// трекинг
	pos, vel, want Pt
	nextTurn       float64
	onT, trackT    float64
	on             bool

	// реакция
	phase      int // 0 ждём, 1 зелёный, 2 слишком рано, 3 показ результата
	phaseStart float64
	waitFor    float64
	greenT     float64
	flashDur   float64
	times      []float64
	flashText  string
}

func NewSession(mode Mode, f Field, baseR, sc float64, seed int64) *Session {
	return &Session{Mode: mode, f: f, baseR: baseR, sc: sc, mul: 1, rng: rand.New(rand.NewSource(seed))}
}

func (s *Session) Done() bool { return s.done }

// SetDurMul задаёт множитель длительности (1, 2 или 4); вызывать до Start.
func (s *Session) SetDurMul(m float64) {
	if m >= 1 {
		s.mul = m
	}
}

func (s *Session) dur() float64 { return baseDur(s.Mode) * s.mul }

func (s *Session) HitPoints() []Pt  { return s.hitPts }
func (s *Session) MissPoints() []Pt { return s.missPts }
func (s *Session) FieldSize() Field { return s.f }

// LastHit — центр и радиус последней сбитой цели.
func (s *Session) LastHit() (Pt, float64) { return s.lastHitPos, s.lastHitR }

func dist(a, b Pt) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *Session) radius() float64 {
	switch s.Mode {
	case ModeMicro:
		return math.Max(s.baseR*0.5, 6*s.sc)
	case ModeHeadline:
		return s.baseR * 0.8
	case ModeTracking:
		return s.baseR * 1.25
	}
	return s.baseR
}

func (s *Session) bounds(r float64) (x0, y0, x1, y1 float64) {
	m := 12 * s.sc
	top := 50 * s.sc // место под HUD
	x0, x1 = r+m, s.f.W-r-m
	y0, y1 = r+top, s.f.H-r-m
	if x1 < x0 {
		x0, x1 = s.f.W/2, s.f.W/2
	}
	if y1 < y0 {
		y0, y1 = s.f.H/2, s.f.H/2
	}
	return
}

func (s *Session) randIn(x0, y0, x1, y1 float64) Pt {
	return Pt{x0 + s.rng.Float64()*(x1-x0), y0 + s.rng.Float64()*(y1-y0)}
}

func (s *Session) cellPos(i int) Pt {
	d := math.Min(s.f.W, s.f.H) * 0.24
	return Pt{s.f.W/2 + float64(i%3-1)*d, s.f.H/2 + float64(i/3-1)*d}
}

func (s *Session) addCell(exclude int) {
	for {
		c := s.rng.Intn(9)
		if c == exclude {
			continue
		}
		used := false
		for _, u := range s.cells {
			if u == c {
				used = true
				break
			}
		}
		if !used {
			s.cells = append(s.cells, c)
			return
		}
	}
}

func (s *Session) Start(t float64) {
	s.t0, s.lastT = t, t
	switch s.Mode {
	case ModeGridshot:
		for len(s.cells) < 3 {
			s.addCell(-1)
		}
	case ModeFlick, ModeHeadline, ModeMicro:
		s.prev = Pt{s.f.W / 2, s.f.H / 2}
		s.spawn(t)
	case ModeTracking:
		s.pos = Pt{s.f.W / 2, s.f.H / 2}
		s.newWant()
		s.vel = s.want
		s.nextTurn = t + 0.5 + 0.9*s.rng.Float64()
	case ModeReaction:
		s.phase = 0
		s.phaseStart = t
		s.waitFor = 1.2 + 2.3*s.rng.Float64()
	}
}

func (s *Session) spawn(t float64) {
	r := s.radius()
	x0, y0, x1, y1 := s.bounds(r)
	var p Pt
	switch s.Mode {
	case ModeMicro:
		if s.n == 0 {
			p = Pt{s.f.W / 2, s.f.H / 2}
		} else {
			for i := 0; i < 40; i++ {
				ang := s.rng.Float64() * 2 * math.Pi
				d := r * (3 + 6*s.rng.Float64())
				p = Pt{s.prev.X + math.Cos(ang)*d, s.prev.Y + math.Sin(ang)*d}
				if p.X >= x0 && p.X <= x1 && p.Y >= y0 && p.Y <= y1 {
					break
				}
			}
			p.X, p.Y = clamp(p.X, x0, x1), clamp(p.Y, y0, y1)
		}
	case ModeFlick:
		minD := 0.25 * math.Min(s.f.W, s.f.H)
		for i := 0; i < 30; i++ {
			p = s.randIn(x0, y0, x1, y1)
			if dist(p, s.prev) >= minD {
				break
			}
		}
	case ModeHeadline:
		y := clamp(s.f.H*0.5, y0, y1)
		minD := 0.2 * s.f.W
		for i := 0; i < 30; i++ {
			p = Pt{x0 + s.rng.Float64()*(x1-x0), y}
			if math.Abs(p.X-s.prev.X) >= minD {
				break
			}
		}
	}
	s.cur = Target{X: p.X, Y: p.Y, R: r}
	s.hasCur = true
	s.spawnT = t
	s.prev = p
	s.n++
}

func (s *Session) newWant() {
	ang := s.rng.Float64() * 2 * math.Pi
	sp := (220 + 240*s.rng.Float64()) * s.sc
	s.want = Pt{math.Cos(ang) * sp, math.Sin(ang) * sp}
}

func (s *Session) Update(t float64, cur Pt) {
	if s.done {
		return
	}
	dt := clamp(t-s.lastT, 0, 0.1)
	s.lastT = t
	s.elapsed = t - s.t0
	switch s.Mode {
	case ModeGridshot, ModeMicro:
		if s.elapsed >= s.dur() {
			s.done = true
		}
	case ModeTracking:
		s.updateTracking(t, dt, cur)
	case ModeReaction:
		s.updateReaction(t)
	}
}

func (s *Session) updateTracking(t, dt float64, cur Pt) {
	r := s.radius()
	if t >= s.nextTurn {
		s.newWant()
		s.nextTurn = t + 0.5 + 0.9*s.rng.Float64()
	}
	k := math.Min(1, dt*4)
	s.vel.X += (s.want.X - s.vel.X) * k
	s.vel.Y += (s.want.Y - s.vel.Y) * k
	s.pos.X += s.vel.X * dt
	s.pos.Y += s.vel.Y * dt
	x0, y0, x1, y1 := s.bounds(r)
	if s.pos.X < x0 {
		s.pos.X, s.vel.X, s.want.X = x0, math.Abs(s.vel.X), math.Abs(s.want.X)
	} else if s.pos.X > x1 {
		s.pos.X, s.vel.X, s.want.X = x1, -math.Abs(s.vel.X), -math.Abs(s.want.X)
	}
	if s.pos.Y < y0 {
		s.pos.Y, s.vel.Y, s.want.Y = y0, math.Abs(s.vel.Y), math.Abs(s.want.Y)
	} else if s.pos.Y > y1 {
		s.pos.Y, s.vel.Y, s.want.Y = y1, -math.Abs(s.vel.Y), -math.Abs(s.want.Y)
	}
	s.on = dist(cur, s.pos) <= r
	if s.on {
		s.onT += dt
	}
	s.trackT += dt
	if s.trackT >= s.dur() {
		s.done = true
	}
}

func (s *Session) updateReaction(t float64) {
	switch s.phase {
	case 0:
		if t-s.phaseStart >= s.waitFor {
			s.phase = 1
			s.greenT = t
		}
	case 2, 3:
		if t-s.phaseStart >= s.flashDur {
			if len(s.times) >= reactN {
				s.done = true
				return
			}
			s.phase = 0
			s.phaseStart = t
			s.waitFor = 1.2 + 2.3*s.rng.Float64()
		}
	}
}

// Click возвращает true, если это было попадание (для звука).
func (s *Session) Click(t float64, p Pt) bool {
	if s.done {
		return false
	}
	switch s.Mode {
	case ModeGridshot, ModeMicro:
		if t-s.t0 >= s.dur() {
			s.done = true
			return false
		}
	}
	switch s.Mode {
	case ModeGridshot:
		for i, c := range s.cells {
			if dist(p, s.cellPos(c)) <= s.baseR {
				s.hits++
				s.hitPts = append(s.hitPts, p)
				s.lastHitPos, s.lastHitR = s.cellPos(c), s.baseR
				s.cells = append(s.cells[:i], s.cells[i+1:]...)
				s.addCell(c)
				return true
			}
		}
		s.misses++
		s.missPts = append(s.missPts, p)
	case ModeFlick, ModeHeadline, ModeMicro:
		if s.hasCur && dist(p, Pt{s.cur.X, s.cur.Y}) <= s.cur.R {
			s.hits++
			s.hitPts = append(s.hitPts, p)
			s.lastHitPos, s.lastHitR = Pt{s.cur.X, s.cur.Y}, s.cur.R
			s.sumRT += t - s.spawnT
			if (s.Mode == ModeFlick && s.hits >= flickN) || (s.Mode == ModeHeadline && s.hits >= headN) {
				s.hasCur = false
				s.done = true
			} else {
				s.spawn(t)
			}
			return true
		}
		s.misses++
		s.missPts = append(s.missPts, p)
	case ModeReaction:
		switch s.phase {
		case 0:
			s.misses++
			s.phase = 2
			s.phaseStart = t
			s.flashDur = 1.0
			s.flashText = "Слишком рано!"
		case 1:
			ms := (t - s.greenT) * 1000
			s.times = append(s.times, ms)
			s.hits++
			s.phase = 3
			s.phaseStart = t
			s.flashDur = 0.8
			s.flashText = fmt.Sprintf("%d мс", int(math.Round(ms)))
			return true
		}
	}
	return false
}

func (s *Session) Result() Result {
	r := Result{Mode: s.Mode, Hits: s.hits, Misses: s.misses, Acc: -1}
	total := s.hits + s.misses
	acc := 0.0
	if total > 0 {
		acc = 100 * float64(s.hits) / float64(total)
	}
	switch s.Mode {
	case ModeGridshot, ModeMicro:
		r.Value, r.Acc = float64(s.hits), acc
	case ModeFlick, ModeHeadline:
		if s.hits > 0 {
			r.Value = s.sumRT / float64(s.hits) * 1000
		}
		r.Acc = acc
	case ModeTracking:
		if s.trackT > 0 {
			r.Value = clamp(s.onT/s.trackT*100, 0, 100)
		}
	case ModeReaction:
		if len(s.times) > 0 {
			sum := 0.0
			for _, v := range s.times {
				sum += v
			}
			r.Value = sum / float64(len(s.times))
		}
	}
	return r
}

func timeLeft(dur, el float64) string {
	return fmt.Sprintf("Осталось %.1f с", math.Max(0, dur-el))
}

func (s *Session) View(t float64) View {
	v := View{}
	switch s.Mode {
	case ModeGridshot:
		for _, c := range s.cells {
			p := s.cellPos(c)
			v.Targets = append(v.Targets, Target{p.X, p.Y, s.baseR, false})
		}
		v.Left = fmt.Sprintf("Попадания: %d", s.hits)
		v.Right = timeLeft(s.dur(), s.elapsed)
		v.Progress = s.elapsed / s.dur()
	case ModeMicro:
		if s.hasCur {
			v.Targets = append(v.Targets, s.cur)
		}
		v.Left = fmt.Sprintf("Попадания: %d", s.hits)
		v.Right = timeLeft(s.dur(), s.elapsed)
		v.Progress = s.elapsed / s.dur()
	case ModeFlick, ModeHeadline:
		total := flickN
		if s.Mode == ModeHeadline {
			total = headN
		}
		if s.hasCur {
			v.Targets = append(v.Targets, s.cur)
		}
		if s.Mode == ModeHeadline {
			v.HasGuide = true
			v.GuideY = s.cur.Y
			if !s.hasCur {
				v.GuideY = s.f.H / 2
			}
		}
		n := s.hits + 1
		if n > total {
			n = total
		}
		v.Left = fmt.Sprintf("Цель: %d / %d", n, total)
		v.Progress = float64(s.hits) / float64(total)
	case ModeTracking:
		v.Targets = append(v.Targets, Target{s.pos.X, s.pos.Y, s.radius(), s.on})
		pct := 0.0
		if s.trackT > 0 {
			pct = s.onT / s.trackT * 100
		}
		v.Left = fmt.Sprintf("На цели: %.0f%%", pct)
		v.Right = timeLeft(s.dur(), s.trackT)
		v.Progress = s.trackT / s.dur()
	case ModeReaction:
		v.Left = fmt.Sprintf("Попытка: %d / %d", min(len(s.times)+1, reactN), reactN)
		v.Progress = float64(len(s.times)) / reactN
		switch s.phase {
		case 0:
			v.BG, v.Center, v.Sub = BGRed, "Ждите…", "Кликайте, когда экран станет зелёным"
		case 1:
			v.BG, v.Center = BGGreen, "Кликайте!"
		case 2:
			v.BG, v.Center, v.Sub = BGAmber, s.flashText, "Попытка повторится"
		case 3:
			v.BG, v.Center = BGNormal, s.flashText
		}
	}
	v.Progress = clamp(v.Progress, 0, 1)
	return v
}
