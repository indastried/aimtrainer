package main

import (
	"encoding/binary"
	"testing"
)

func TestSynthWavHeader(t *testing.T) {
	w := synthWav(100, func(t float64) float64 { return 2 }) // выше диапазона — обрежется
	n := 22050 * 100 / 1000
	if len(w) != 44+n*2 {
		t.Fatalf("len %d, want %d", len(w), 44+n*2)
	}
	if string(w[0:4]) != "RIFF" || string(w[8:12]) != "WAVE" || string(w[36:40]) != "data" {
		t.Fatal("bad chunk ids")
	}
	if got := binary.LittleEndian.Uint32(w[4:8]); int(got) != len(w)-8 {
		t.Fatalf("RIFF size %d", got)
	}
	if got := binary.LittleEndian.Uint32(w[40:44]); int(got) != n*2 {
		t.Fatalf("data size %d", got)
	}
	if v := int16(binary.LittleEndian.Uint16(w[44:])); v != 32767 {
		t.Fatalf("sample must be clipped to 32767, got %d", v)
	}
}

func TestMakeWavsNotEmpty(t *testing.T) {
	for i, w := range makeWavs() {
		if len(w) < 100 {
			t.Errorf("wav %d too short", i)
		}
	}
}
