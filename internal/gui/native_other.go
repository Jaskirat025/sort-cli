//go:build !windows

package gui

import "io"

// LaunchNative on non-Windows platforms launches the local Studio interface.
func LaunchNative(opts Options, stdout io.Writer) error {
	return LaunchServerFallback(opts, stdout)
}
