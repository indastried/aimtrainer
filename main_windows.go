package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

func main() {
	runtime.LockOSThread()
	defer func() {
		if r := recover(); r != nil {
			clipCursor(nil)
			msgBox("AimTrainer", fmt.Sprint("Критическая ошибка: ", r), 0x10)
		}
	}()

	pSetProcessDPIAware.Call()
	pTimeBeginPeriod.Call(1)
	defer pTimeEndPeriod.Call(1)

	app = newApp()
	app.create()

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
