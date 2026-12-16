package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tmpStore(t *testing.T) *Store {
	t.Helper()
	return LoadStore(filepath.Join(t.TempDir(), "sub", "data.json"))
}

func TestLoadStoreDefaults(t *testing.T) {
	s := tmpStore(t)
	if s.Settings.Size != 1 || !s.Settings.Sound {
		t.Fatalf("bad defaults: %+v", s.Settings)
	}
	if s.Records == nil || s.History == nil {
		t.Fatal("maps must be initialised")
	}
}

func TestLoadStoreCorruptedFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(p, []byte("{ не json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := LoadStore(p)
	if s.Settings.Size != 1 || !s.Settings.Sound {
		t.Fatalf("corrupted file must give defaults, got %+v", s.Settings)
	}
}

func TestLoadStoreClampsSettings(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.json")
	js := `{"settings":{"size":9,"color":-3,"dur":7,"crosshair":50,"soundtype":-1}}`
	if err := os.WriteFile(p, []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	st := LoadStore(p).Settings
	if st.Size != 1 || st.Color != 0 || st.Dur != 0 || st.Crosshair != 0 || st.SoundType != 0 {
		t.Fatalf("settings not clamped: %+v", st)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := tmpStore(t)
	s.Settings.Color = 2
	s.AddKey("gridshot", true, Entry{V: 33, Acc: 90, T: 1})
	s.MarkDay(time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("tmp file must not remain after Save")
	}
	l := LoadStore(s.path)
	if l.Settings.Color != 2 || l.Records["gridshot"].V != 33 || len(l.Days) != 1 {
		t.Fatalf("round trip lost data: %+v", l)
	}
}

func TestAddKeyRecords(t *testing.T) {
	s := tmpStore(t)
	if !s.AddKey("a", true, Entry{V: 10}) {
		t.Fatal("first attempt is always a record")
	}
	if s.AddKey("a", true, Entry{V: 9}) {
		t.Fatal("lower value is not a record when higher is better")
	}
	if !s.AddKey("a", true, Entry{V: 11}) {
		t.Fatal("higher value must be a record")
	}
	if s.Records["a"].V != 11 {
		t.Fatalf("record = %v", s.Records["a"].V)
	}
	s.AddKey("b", false, Entry{V: 300})
	if s.AddKey("b", false, Entry{V: 350}) {
		t.Fatal("slower time is not a record")
	}
	if !s.AddKey("b", false, Entry{V: 280}) {
		t.Fatal("faster time must be a record")
	}
}

func TestHistoryLimit(t *testing.T) {
	s := tmpStore(t)
	for i := 1; i <= historyMax+5; i++ {
		s.AddKey("k", true, Entry{V: float64(i)})
	}
	h := s.History["k"]
	if len(h) != historyMax {
		t.Fatalf("history len %d, want %d", len(h), historyMax)
	}
	if h[0].V != 6 || h[len(h)-1].V != float64(historyMax+5) {
		t.Fatalf("wrong window: first=%v last=%v", h[0].V, h[len(h)-1].V)
	}
}

func TestResetKeysKeepsDays(t *testing.T) {
	s := tmpStore(t)
	s.AddKey("a", true, Entry{V: 1})
	s.AddKey("b", true, Entry{V: 2})
	s.MarkDay(time.Now())
	s.ResetKeys("a")
	if _, ok := s.Records["a"]; ok || len(s.History["a"]) != 0 {
		t.Fatal("a must be reset")
	}
	if _, ok := s.Records["b"]; !ok {
		t.Fatal("b must stay")
	}
	if len(s.Days) != 1 {
		t.Fatal("days must stay")
	}
}

func TestMarkDayNoDuplicatesAndCap(t *testing.T) {
	s := tmpStore(t)
	d := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	s.MarkDay(d)
	s.MarkDay(d.Add(3 * time.Hour))
	if len(s.Days) != 1 {
		t.Fatalf("duplicate day stored: %v", s.Days)
	}
	for i := 0; i < 500; i++ {
		s.MarkDay(d.AddDate(0, 0, i))
	}
	if len(s.Days) != 400 {
		t.Fatalf("days cap: %d", len(s.Days))
	}
}

func TestStreak(t *testing.T) {
	now := time.Date(2026, 6, 10, 15, 0, 0, 0, time.UTC)
	mk := func(offsets ...int) *Store {
		s := &Store{}
		for _, o := range offsets {
			s.MarkDay(now.AddDate(0, 0, o))
		}
		return s
	}
	if n := mk().Streak(now); n != 0 {
		t.Errorf("empty: %d", n)
	}
	if n := mk(0, -1, -2).Streak(now); n != 3 {
		t.Errorf("today+2: %d", n)
	}
	s := mk(-1, -2)
	if n := s.Streak(now); n != 2 || s.TrainedToday(now) {
		t.Errorf("not trained today yet, streak must survive: %d", n)
	}
	if n := mk(-2, -3).Streak(now); n != 0 {
		t.Errorf("gap of a day resets: %d", n)
	}
	if n := mk(0, -2).Streak(now); n != 1 {
		t.Errorf("hole in the middle: %d", n)
	}
}

func TestMean(t *testing.T) {
	if Mean(nil) != 0 {
		t.Fatal("empty mean")
	}
	if Mean([]float64{1, 2, 6}) != 3 {
		t.Fatal("mean")
	}
}

func TestComputeTrend(t *testing.T) {
	if ComputeTrend([]float64{5}, true).OK {
		t.Fatal("one value gives no trend")
	}
	tr := ComputeTrend([]float64{10, 20}, true)
	if !tr.OK || tr.K != 1 || tr.Percent != 100 {
		t.Fatalf("%+v", tr)
	}
	tr = ComputeTrend([]float64{400, 300}, false) // время: меньше = лучше
	if tr.Percent <= 0 {
		t.Fatalf("faster must be positive: %+v", tr)
	}
	tr = ComputeTrend([]float64{1, 2, 3, 4, 5, 6, 7, 8}, true)
	if tr.K != 3 {
		t.Fatalf("k capped at 3, got %d", tr.K)
	}
	tr = ComputeTrend([]float64{0, 5}, true)
	if !tr.OK || tr.Percent != 0 {
		t.Fatalf("zero baseline must not divide: %+v", tr)
	}
}
