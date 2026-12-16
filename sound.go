package main

import (
	"encoding/binary"
	"math"
)

// makeWavs — четыре варианта звука попадания.
func makeWavs() [4][]byte {
	return [4][]byte{
		synthWav(60, func(t float64) float64 { return math.Sin(2*math.Pi*1500*t) * math.Exp(-t*60) * 0.5 }),
		synthWav(160, func(t float64) float64 {
			return (math.Sin(2*math.Pi*2400*t) + 0.3*math.Sin(2*math.Pi*4800*t)) * math.Exp(-t*22) * 0.4
		}),
		synthWav(90, func(t float64) float64 {
			return (math.Sin(2*math.Pi*300*t) + 0.5*math.Sin(2*math.Pi*150*t)) * math.Exp(-t*40) * 0.6
		}),
		synthWav(70, func(t float64) float64 { // быстрый взлёт тона 900 → 2200 Гц
			f := 900 + 1300*math.Min(t/0.06, 1)
			return math.Sin(2*math.Pi*f*t) * math.Exp(-t*30) * 0.5
		}),
	}
}

// synthWav строит моно-WAV 22050 Гц длиной ms миллисекунд по функции амплитуды от времени.
func synthWav(ms int, f func(t float64) float64) []byte {
	const rate = 22050
	n := rate * ms / 1000
	data := make([]byte, n*2)
	for i := 0; i < n; i++ {
		v := clamp(f(float64(i)/rate), -1, 1)
		binary.LittleEndian.PutUint16(data[i*2:], uint16(int16(v*32767)))
	}
	b := make([]byte, 0, 44+len(data))
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(data)))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint32(b, rate)
	b = binary.LittleEndian.AppendUint32(b, rate*2)
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(data)))
	return append(b, data...)
}
