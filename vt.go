//go:build !windows

package vt

// Enable VT mode for Windows terminal.
// Does nothing and returns nil on any other OS.
func Enable() error {
	return nil
}
