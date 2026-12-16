package main

import (
	"math"
	"testing"
)

func newTestSession(m Mode, seed int64) *Session {
	return NewSession(m, Field{1000, 700}, 22, 1, seed)
}

func TestStatKey(t *testing.T) {
	cases := []struct {
		m    Mode
		dur  int
		want string
	}{
		{ModeGridshot, 0, "gridshot"},
		{ModeGridshot, 1, "gridshot@x2"},
		{ModeMicro, 2, "micro@x4"},
		{ModeFlick, 2, "flick"}, // не таймерный режим — длительность не влияет
		{ModeGridshot, 99, "gridshot@x4"},
	}
	for _, c := range cases {
		if got := StatKey(c.m, c.dur); got != c.want {
			t.Errorf("StatKey(%v,%d)=%q, want %q", c.m, c.dur, got, c.want)
		}
	}
}

func TestModeSeconds(t *testing.T) {
	if got := ModeSeconds(ModeGridshot, 2); got != 120 {
		t.Errorf("gridshot x4 = %d, want 120", got)
	}
	if got := ModeSeconds(ModeTracking, 1); got != 40 {
		t.Errorf("tracking x2 = %d, want 40", got)
	}
	if got := ModeSeconds(ModeFlick, 1); got != 0 {
		t.Errorf("flick = %d, want 0", got)
	}
}

func TestFormat(t *testing.T) {
	if got := FormatValue(ModeTracking, 55.57); got != "55.6%" {
		t.Errorf("tracking: %q", got)
	}
	if got := FormatValue(ModeFlick, 412.4); got != "412 мс" {
		t.Errorf("flick: %q", got)
	}
	if got := FormatEntry(ModeGridshot, 40, 91.4); got != "40 · точность 91%" {
		t.Errorf("entry: %q", got)
	}
	if got := FormatEntry(ModeFlick, 300, 90); got != "300 мс" {
		t.Errorf("flick entry shows accuracy: %q", got)
	}
}

func TestGridshotHitReplacesTarget(t *testing.T) {
	s := newTestSession(ModeGridshot, 1)
	s.Start(0)
	if len(s.cells) != 3 {
		t.Fatalf("want 3 targets, got %d", len(s.cells))
	}
	c := s.cells[0]
	if !s.Click(0.5, s.cellPos(c)) {
		t.Fatal("click on target must hit")
	}
	if len(s.cells) != 3 {
		t.Fatalf("target count after hit = %d, want 3", len(s.cells))
	}
	for _, x := range s.cells {
		if x == c {
			t.Fatal("new target spawned in the same cell")
		}
	}
	if s.Click(0.6, Pt{-500, -500}) {
		t.Fatal("click far away must miss")
	}
	r := s.Result()
	if r.Hits != 1 || r.Misses != 1 || r.Value != 1 || math.Abs(r.Acc-50) > 1e-9 {
		t.Fatalf("bad result: %+v", r)
	}
	if len(s.HitPoints()) != 1 || len(s.MissPoints()) != 1 {
		t.Fatal("hit/miss points not recorded")
	}
}

func TestGridshotFinishesByTime(t *testing.T) {
	s := newTestSession(ModeGridshot, 2)
	s.Start(0)
	s.Update(29.9, Pt{})
	if s.Done() {
		t.Fatal("finished too early")
	}
	s.Update(30.1, Pt{})
	if !s.Done() {
		t.Fatal("must finish after 30 s")
	}
}

func TestDurationMultiplier(t *testing.T) {
	s := newTestSession(ModeGridshot, 3)
	s.SetDurMul(2)
	s.Start(0)
	s.Update(59, Pt{})
	if s.Done() {
		t.Fatal("x2 round must last 60 s")
	}
	s.Update(60.5, Pt{})
	if !s.Done() {
		t.Fatal("x2 round must finish after 60 s")
	}
}

func TestFlickFinishesAfterNHits(t *testing.T) {
	s := newTestSession(ModeFlick, 4)
	s.Start(0)
	for i := 0; i < flickN; i++ {
		if s.Done() {
			t.Fatalf("done after %d hits", i)
		}
		p := Pt{s.cur.X, s.cur.Y}
		if !s.Click(float64(i+1)*0.5, p) {
			t.Fatalf("hit %d missed", i)
		}
	}
	if !s.Done() {
		t.Fatal("must be done after all targets")
	}
	if v := s.Result().Value; math.Abs(v-500) > 1e-6 {
		t.Fatalf("avg reaction = %v ms, want 500", v)
	}
}

func TestHeadlineTargetsOnOneLine(t *testing.T) {
	s := newTestSession(ModeHeadline, 5)
	s.Start(0)
	y := s.cur.Y
	for i := 0; i < 10; i++ {
		s.Click(float64(i), Pt{s.cur.X, s.cur.Y})
		if s.hasCur && s.cur.Y != y {
			t.Fatalf("target moved off the line: %v != %v", s.cur.Y, y)
		}
	}
}

func TestTargetsStayInBounds(t *testing.T) {
	for _, m := range []Mode{ModeFlick, ModeMicro, ModeHeadline} {
		s := newTestSession(m, 6)
		s.Start(0)
		for i := 0; i < 200 && !s.Done(); i++ {
			x0, y0, x1, y1 := s.bounds(s.cur.R)
			if s.cur.X < x0-1e-9 || s.cur.X > x1+1e-9 || s.cur.Y < y0-1e-9 || s.cur.Y > y1+1e-9 {
				t.Fatalf("mode %v: target %+v out of bounds", m, s.cur)
			}
			s.Click(float64(i)*0.01, Pt{s.cur.X, s.cur.Y})
		}
	}
}

func TestTrackingScoresTimeOnTarget(t *testing.T) {
	s := newTestSession(ModeTracking, 7)
	s.Start(0)
	now := 0.0
	for !s.Done() && now < 60 {
		now += 0.01
		s.Update(now, s.pos) // курсор всё время на цели
	}
	if !s.Done() {
		t.Fatal("tracking never finished")
	}
	if v := s.Result().Value; v < 99 {
		t.Fatalf("always on target, got %.1f%%", v)
	}

	s = newTestSession(ModeTracking, 7)
	s.Start(0)
	now = 0
	for !s.Done() && now < 60 {
		now += 0.01
		s.Update(now, Pt{-9999, -9999})
	}
	if v := s.Result().Value; v != 0 {
		t.Fatalf("never on target, got %.1f%%", v)
	}
}

func TestReactionEarlyClickRepeatsAttempt(t *testing.T) {
	s := newTestSession(ModeReaction, 8)
	s.Start(0)
	if s.Click(0.1, Pt{}) {
		t.Fatal("early click must not count as hit")
	}
	if s.phase != 2 || len(s.times) != 0 {
		t.Fatalf("phase=%d times=%d", s.phase, len(s.times))
	}
}

func TestReactionFullRun(t *testing.T) {
	s := newTestSession(ModeReaction, 9)
	s.Start(0)
	now := 0.0
	for !s.Done() && now < 120 {
		now += 0.005
		s.Update(now, Pt{})
		if s.phase == 1 && now-s.greenT >= 0.25 {
			s.Click(now, Pt{})
		}
	}
	if !s.Done() {
		t.Fatal("reaction never finished")
	}
	if len(s.times) != reactN {
		t.Fatalf("got %d attempts, want %d", len(s.times), reactN)
	}
	if v := s.Result().Value; v < 240 || v > 270 {
		t.Fatalf("avg = %.0f ms, want about 250", v)
	}
}

func TestSessionDeterministicBySeed(t *testing.T) {
	a, b := newTestSession(ModeFlick, 42), newTestSession(ModeFlick, 42)
	a.Start(0)
	b.Start(0)
	if a.cur != b.cur {
		t.Fatalf("same seed gave different targets: %+v vs %+v", a.cur, b.cur)
	}
}

func TestClamp(t *testing.T) {
	if clamp(5, 0, 3) != 3 || clamp(-1, 0, 3) != 0 || clamp(2, 0, 3) != 2 {
		t.Fatal("clamp is wrong")
	}
}
