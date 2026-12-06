package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"golang.org/x/sys/windows"
	"os"
	"unsafe"
)

type trayPoint struct{ X, Y int32 }
type trayRect struct{ Left, Top, Right, Bottom int32 }
type trayMonitor struct {
	Size          uint32
	Monitor, Work trayRect
	Flags         uint32
}

func positionTray(_ fyne.Window) {
	dll := windows.NewLazySystemDLL("user32.dll")
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf("iClipboard-tray-%d", os.Getpid()))
	hwnd, _, _ := dll.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(name)))
	if hwnd == 0 {
		return
	}
	var cursor trayPoint
	if ok, _, _ := dll.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	var bounds trayRect
	if ok, _, _ := dll.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&bounds))); ok == 0 {
		return
	}
	cursorRect := trayRect{cursor.X, cursor.Y, cursor.X + 1, cursor.Y + 1}
	monitor, _, _ := dll.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&cursorRect)), 2)
	info := trayMonitor{Size: uint32(unsafe.Sizeof(trayMonitor{}))}
	if ok, _, _ := dll.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return
	}
	width, height := bounds.Right-bounds.Left, bounds.Bottom-bounds.Top
	x, y := cursor.X-width+16, cursor.Y-height-12
	if x < info.Work.Left+8 {
		x = info.Work.Left + 8
	}
	if x+width > info.Work.Right-8 {
		x = info.Work.Right - width - 8
	}
	if y < info.Work.Top+8 {
		y = info.Work.Top + 8
	}
	if y+height > info.Work.Bottom-8 {
		y = info.Work.Bottom - height - 8
	}
	_, _, _ = dll.NewProc("SetWindowPos").Call(hwnd, ^uintptr(0), uintptr(x), uintptr(y), 0, 0, 0x0011)
}
