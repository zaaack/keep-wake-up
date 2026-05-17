//go:build windows

package mouse

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

type point struct {
	X int32
	Y int32
}

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetCursorPos     = user32.NewProc("SetCursorPos")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procMouseEvent       = user32.NewProc("mouse_event")

	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

const (
	smCXScreen      = 0
	smCYScreen      = 1
	mouseEventMove  = 0x0001
	esContinuous    = 0x80000000
	esDisplayRequired = 0x00000002
	esSystemRequired  = 0x00000001
)

func Nudge(offset int) error {
	if offset <= 0 {
		offset = 1
	}

	procMouseEvent.Call(mouseEventMove, uintptr(offset), 0, 0, 0)
	time.Sleep(50 * time.Millisecond)
	var dx int32 = int32(-offset)
	procMouseEvent.Call(mouseEventMove, uintptr(dx), 0, 0, 0)
	return nil
}

func currentPosition() (point, error) {
	var pos point
	ret, _, err := procGetCursorPos.Call(uintptr(unsafePointer(&pos)))
	if ret == 0 {
		return point{}, fmt.Errorf("GetCursorPos failed: %w", err)
	}
	return pos, nil
}

func setPosition(x, y int32) error {
	ret, _, err := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if ret == 0 {
		return fmt.Errorf("SetCursorPos failed: %w", err)
	}
	return nil
}

func screenBounds() (int32, int32, error) {
	x, _, errX := procGetSystemMetrics.Call(uintptr(smCXScreen))
	y, _, errY := procGetSystemMetrics.Call(uintptr(smCYScreen))
	if x == 0 || y == 0 {
		if errX != syscall.Errno(0) {
			return 0, 0, fmt.Errorf("GetSystemMetrics width failed: %w", errX)
		}
		if errY != syscall.Errno(0) {
			return 0, 0, fmt.Errorf("GetSystemMetrics height failed: %w", errY)
		}
	}
	return int32(x), int32(y), nil
}

func NudgeRel() {
	procMouseEvent.Call(mouseEventMove, 1, 0, 0, 0)
	time.Sleep(50 * time.Millisecond)
	var dx int32 = -1
	procMouseEvent.Call(mouseEventMove, uintptr(dx), 0, 0, 0)
}

func PreventSleep() {
	procSetThreadExecutionState.Call(uintptr(esContinuous | esDisplayRequired | esSystemRequired))
}

func clamp(v, min, max int32) int32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func unsafePointer[T any](v *T) unsafe.Pointer {
	return unsafe.Pointer(v)
}
