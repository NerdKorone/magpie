//go:build !windows

package ui

// EnableVT is a no-op: terminals outside Windows already speak ANSI.
func EnableVT(fd uintptr) {}
