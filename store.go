package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const historyMax = 10

type Settings struct {
	Size       int  `json:"size"`  // 0 малые, 1 средние, 2 большие
	Color      int  `json:"color"` // 0 зелёные, 1 красные, 2 жёлтые, 3 голубые
	Sound      bool `json:"sound"`
	Fullscreen bool `json:"fullscreen"`
	Dur        int  `json:"dur"`       // 0, 1, 2 — длительность раунда ×1, ×2, ×4
	Crosshair  int  `json:"crosshair"` // 0 крест, 1 точка, 2 кольцо, 3 обычный курсор
	CrossTint  bool `json:"crosstint"` // прицел в цвет целей
	SoundType  int  `json:"soundtype"` // 0 клик, 1 дзынь, 2 бас, 3 пик
}

type Entry struct {
	V    float64 `json:"v"`
	Acc  float64 `json:"acc"`
	T    int64   `json:"t"`
	Size int     `json:"size"`
}

type Store struct {
	path     string
	Settings Settings           `json:"settings"`
	Records  map[string]Entry   `json:"records"`
	History  map[string][]Entry `json:"history"`
	Days     []string           `json:"days"` // дни тренировок (для серии)
}

// dataDir — папка данных программы: %APPDATA%\AimTrainer; пусто, если определить не удалось.
func dataDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		if d, err := os.UserConfigDir(); err == nil {
			base = d
		}
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, "AimTrainer")
}

func storePath() string {
	d := dataDir()
	if d == "" {
		return "aimtrainer_data.json"
	}
	return filepath.Join(d, "data.json")
}

func LoadStore(path string) *Store {
	s := &Store{path: path}
	// значения по умолчанию: их сохраняют и файл без настроек, и повреждённый файл
	s.Settings = Settings{Size: 1, Sound: true}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, s)
	}
	if s.Settings.Size < 0 || s.Settings.Size > 2 {
		s.Settings.Size = 1
	}
	if s.Settings.Color < 0 || s.Settings.Color > 3 {
		s.Settings.Color = 0
	}
	if s.Settings.Dur < 0 || s.Settings.Dur > 2 {
		s.Settings.Dur = 0
	}
	if s.Settings.Crosshair < 0 || s.Settings.Crosshair > 3 {
		s.Settings.Crosshair = 0
	}
	if s.Settings.SoundType < 0 || s.Settings.SoundType > 3 {
		s.Settings.SoundType = 0
	}
	if s.Records == nil {
		s.Records = map[string]Entry{}
	}
	if s.History == nil {
		s.History = map[string][]Entry{}
	}
	return s
}

func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// AddKey кладёт попытку в историю (последние historyMax) по ключу и сообщает, побит ли рекорд.
func (s *Store) AddKey(key string, higherBetter bool, e Entry) bool {
	h := append(s.History[key], e)
	if len(h) > historyMax {
		h = h[len(h)-historyMax:]
	}
	s.History[key] = h
	rec, ok := s.Records[key]
	better := !ok || (higherBetter && e.V > rec.V) || (!higherBetter && e.V < rec.V)
	if better {
		s.Records[key] = e
	}
	return better
}

// ResetKeys удаляет рекорды и историю по указанным ключам. Дни серии не трогает.
func (s *Store) ResetKeys(keys ...string) {
	for _, k := range keys {
		delete(s.History, k)
		delete(s.Records, k)
	}
}

func dayKey(t time.Time) string { return t.Format("2006-01-02") }

// MarkDay отмечает день тренировки.
func (s *Store) MarkDay(t time.Time) {
	k := dayKey(t)
	for _, d := range s.Days {
		if d == k {
			return
		}
	}
	s.Days = append(s.Days, k)
	if len(s.Days) > 400 {
		s.Days = s.Days[len(s.Days)-400:]
	}
}

// TrainedToday — была ли сегодня хотя бы одна тренировка.
func (s *Store) TrainedToday(now time.Time) bool {
	k := dayKey(now)
	for _, d := range s.Days {
		if d == k {
			return true
		}
	}
	return false
}

// Streak — сколько дней подряд были тренировки. Если сегодня ещё не тренировались,
// серия считается до вчерашнего дня и не обнуляется.
func (s *Store) Streak(now time.Time) int {
	set := make(map[string]bool, len(s.Days))
	for _, d := range s.Days {
		set[d] = true
	}
	day := now
	if !set[dayKey(day)] {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for set[dayKey(day)] {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

func Mean(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t / float64(len(v))
}

// Trend: Percent > 0 — последние попытки лучше первых.
type Trend struct {
	OK      bool
	K       int
	Percent float64
}

// ComputeTrend сравнивает среднее последних k попыток со средним первых k (vals — от старых к новым).
func ComputeTrend(vals []float64, higherBetter bool) Trend {
	n := len(vals)
	if n < 2 {
		return Trend{}
	}
	k := n / 2
	if k > 3 {
		k = 3
	}
	first, last := Mean(vals[:k]), Mean(vals[n-k:])
	if first == 0 {
		return Trend{OK: true, K: k}
	}
	p := (last - first) / first * 100
	if !higherBetter {
		p = -p
	}
	return Trend{OK: true, K: k, Percent: p}
}
