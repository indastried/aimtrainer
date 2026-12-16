package main

import "testing"

// playBot гоняет бота против настоящей сессии так же, как это делает таймер приложения.
func playBot(m Mode, seed int64) (Result, *Session) {
	s := NewSession(m, Field{1200, 720}, 22, 1, seed)
	s.Start(0)
	var d demoBot
	d.reset(s, Pt{600, 360}, 0)
	for now := 0.0; now < 150 && !s.Done(); now += 0.01 {
		if d.think(now, s.View(now), m) {
			s.Click(now, d.pos)
		}
		s.Update(now, d.pos)
	}
	return s.Result(), s
}

func TestDemoBotFinishesEveryMode(t *testing.T) {
	for _, m := range []Mode{ModeGridshot, ModeFlick, ModeTracking, ModeMicro, ModeReaction, ModeHeadline} {
		r, s := playBot(m, 3)
		if !s.Done() {
			t.Errorf("%s: bot got stuck (hits=%d misses=%d)", modeInfos[m].ID, r.Hits, r.Misses)
		}
	}
}

func TestDemoBotMissesSometimesButMostlyHits(t *testing.T) {
	r, _ := playBot(ModeGridshot, 3)
	if r.Misses == 0 {
		t.Fatalf("bot never misses: %+v", r)
	}
	if r.Acc < 75 || r.Acc > 97 {
		t.Fatalf("accuracy %.0f%% looks unnatural: %+v", r.Acc, r)
	}
	if r.Hits < 40 || r.Hits > 90 {
		t.Fatalf("hits per 30 s = %d is not human-like", r.Hits)
	}
}

func TestDemoBotTrackingStaysOnTarget(t *testing.T) {
	if r, _ := playBot(ModeTracking, 3); r.Value < 90 {
		t.Fatalf("tracking only %.0f%%", r.Value)
	}
}

func TestDemoBotReaction(t *testing.T) {
	r, _ := playBot(ModeReaction, 3)
	if r.Value < 230 || r.Value > 280 {
		t.Fatalf("reaction %.0f ms", r.Value)
	}
}
