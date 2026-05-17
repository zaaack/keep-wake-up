//go:build !windows

package mouse

import "fmt"

func Nudge(offset int) error {
	return fmt.Errorf("mouse nudge is only implemented on Windows")
}

func NudgeRel() {}

func PreventSleep() {}
