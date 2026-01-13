//go:build !windows

package vt

func Enable() error {
	// on any OS except Windows just return nil
	return nil
}
