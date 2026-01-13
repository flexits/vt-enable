package vt

import (
	"os"

	"golang.org/x/sys/windows"
)

// Enable VT mode for Windows terminal.
// Does nothing and returns nil on any other OS.
func Enable() error {
	h := windows.Handle(os.Stdout.Fd())
	var originalMode uint32
	err := windows.GetConsoleMode(h, &originalMode)
	if err != nil {
		return err
	}
	err = windows.SetConsoleMode(h,
		originalMode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	if err != nil {
		return err
	}
	return nil
}
