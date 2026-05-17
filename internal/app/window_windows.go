package app

import (
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procFindWindow   = user32.NewProc("FindWindowW")
	procShowWindow   = user32.NewProc("ShowWindow")
	procIsWindowVisible = user32.NewProc("IsWindowVisible")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

const (
	SW_HIDE            = 0
	SW_SHOW            = 5
	SW_MINIMIZE        = 6
	SW_RESTORE         = 9
)

func findWindowByTitle(title string) uintptr {
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	return hwnd
}

func hideWindow(title string) {
	hwnd := findWindowByTitle(title)
	if hwnd != 0 {
		procShowWindow.Call(hwnd, SW_HIDE)
	}
}

func showWindow(title string) {
	hwnd := findWindowByTitle(title)
	if hwnd != 0 {
		procShowWindow.Call(hwnd, SW_SHOW)
		procSetForegroundWindow.Call(hwnd)
	}
}

func isWindowVisible(title string) bool {
	hwnd := findWindowByTitle(title)
	if hwnd == 0 {
		return false
	}
	ret, _, _ := procIsWindowVisible.Call(hwnd)
	return ret != 0
}
