package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pShowWindow         = user32.NewProc("ShowWindow")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pSetTimer           = user32.NewProc("SetTimer")
	pKillTimer          = user32.NewProc("KillTimer")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pSetCursorPos       = user32.NewProc("SetCursorPos")
	pScreenToClient     = user32.NewProc("ScreenToClient")
	pClientToScreen     = user32.NewProc("ClientToScreen")
	pClipCursor         = user32.NewProc("ClipCursor")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
	pGetWindowLongPtrW  = user32.NewProc("GetWindowLongPtrW")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pGetMonitorInfoW    = user32.NewProc("GetMonitorInfoW")
	pMonitorFromWindow  = user32.NewProc("MonitorFromWindow")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pIsZoomed           = user32.NewProc("IsZoomed")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pSetCursor          = user32.NewProc("SetCursor")

	pShellExecuteW = shell32.NewProc("ShellExecuteW")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pEllipse                = gdi32.NewProc("Ellipse")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pPolyline               = gdi32.NewProc("Polyline")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	pTimeBeginPeriod = winmm.NewProc("timeBeginPeriod")
	pTimeEndPeriod   = winmm.NewProc("timeEndPeriod")
	pPlaySoundW      = winmm.NewProc("PlaySoundW")

	pGdiplusStartup       = gdiplus.NewProc("GdiplusStartup")
	pGdiplusShutdown      = gdiplus.NewProc("GdiplusShutdown")
	pGdipCreateFromHDC    = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics   = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipCreateSolidFill  = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush      = gdiplus.NewProc("GdipDeleteBrush")
	pGdipFillEllipseI     = gdiplus.NewProc("GdipFillEllipseI")
)

const (
	wmCreate        = 0x0001
	wmDestroy       = 0x0002
	wmMove          = 0x0003
	wmSize          = 0x0005
	wmActivate      = 0x0006
	wmSetCursor     = 0x0020
	wmPaint         = 0x000F
	wmEraseBkgnd    = 0x0014
	wmGetMinMaxInfo = 0x0024
	wmKeyDown       = 0x0100
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201

	vkReturn = 0x0D
	vkEscape = 0x1B
	vkSpace  = 0x20
	vkUp     = 0x26
	vkDown   = 0x28
	vkR      = 0x52
	vkF11    = 0x7A

	wsOverlappedWindow = 0x00CF0000
	wsClipChildren     = 0x02000000
	wsPopup            = 0x80000000
	wsVisible          = 0x10000000

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	swShow     = 5
	swMaximize = 3
	swRestore  = 9

	swpNoZOrder     = 0x0004
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040

	srcCopy = 0x00CC0020

	dtLeft        = 0x0000
	dtCenter      = 0x0001
	dtRight       = 0x0002
	dtVCenter     = 0x0004
	dtWordBreak   = 0x0010
	dtSingleLine  = 0x0020
	dtCalcRect    = 0x0400
	dtNoPrefix    = 0x0800
	dtEndEllipsis = 0x8000

	psSolid     = 0
	nullPen     = 8
	transparent = 1
	logPixelsX  = 88

	idcArrow = 32512

	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004

	monitorDefaultToNearest = 2
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	_       uint32
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Rc        rect
	Restore   int32
	IncUpdate int32
	Rgb       [32]byte
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type minMaxInfo struct {
	Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point
}

type gdiplusStartupInput struct {
	Version           uint32
	DebugCallback     uintptr
	SuppressBGThread  int32
	SuppressExtCodecs int32
}

func loWord(v uintptr) int { return int(int16(v & 0xFFFF)) }
func hiWord(v uintptr) int { return int(int16((v >> 16) & 0xFFFF)) }

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func msgBox(title, text string, flags uintptr) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), flags)
}

// msgBoxAsk — окно с вопросом; возвращает код нажатой кнопки (6 — «Да»).
func msgBoxAsk(owner uintptr, title, text string, flags uintptr) uintptr {
	r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), flags)
	return r
}

func clipCursor(r *rect) {
	if r == nil {
		pClipCursor.Call(0)
		return
	}
	pClipCursor.Call(uintptr(unsafe.Pointer(r)))
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

const (
	authorName = "https://t.me/ISKDRNV"
	authorURL  = "https://t.me/ISKDRNV"
)

// openURL открывает ссылку в браузере по умолчанию.
func openURL(link string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(link))), 0, 0, swShow)
}
