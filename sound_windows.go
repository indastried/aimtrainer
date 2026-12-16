package main

import (
	"unsafe"
)

func playHit(kind int) {
	if kind < 0 || kind >= len(hitWavs) || len(hitWavs[kind]) == 0 {
		return
	}
	pPlaySoundW.Call(uintptr(unsafe.Pointer(&hitWavs[kind][0])), 0, sndMemory|sndAsync|sndNoDefault)
}
