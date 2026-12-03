//go:build windows

package logger

// stopChildren has no process group to signal on Windows; children end when
// their pipes to madock close.
func stopChildren() {}
