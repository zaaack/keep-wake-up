//go:build windows

package mouse

import (
	"fmt"
	"syscall"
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
)

const (
	smCXScreen = 0
	smCYScreen = 1
)

func Nudge(offset int) error {
	if offset <= 0 {
		offset = 1
	}

	pos, err := currentPosition()
	if err != nil {
		return err
	}

	maxX, maxY, err := screenBounds()
	if err != nil {
		return err
	}

	targetX := clamp(pos.X+int32(offset), 0, maxX-1)
	targetY := pos.Y
	if targetX == pos.X {
		targetX = clamp(pos.X-int32(offset), 0, maxX-1)
	}
	if targetX == pos.X && targetY == pos.Y {
		targetY = clamp(pos.Y+int32(offset), 0, maxY-1)
	}
	if targetX == pos.X && targetY == pos.Y {
		targetY = clamp(pos.Y-int32(offset), 0, maxY-1)
	}

	if err := setPosition(targetX, targetY); err != nil {
		return err
	}

	return setPosition(pos.X, pos.Y)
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
