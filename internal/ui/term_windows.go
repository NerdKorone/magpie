//go:build windows

package ui

import (
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode     = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode     = kernel32.NewProc("SetConsoleMode")
	procSetConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
)

const enableVirtualTerminalProcessing = 0x0004

// EnableVT switches the console into UTF-8 mode with ANSI escapes enabled.
// Older consoles that refuse the call simply keep their default behaviour.
func EnableVT(fd uintptr) {
	procSetConsoleOutputCP.Call(65001)
	var mode uint32
	if r, _, _ := procGetConsoleMode.Call(fd, uintptr(unsafe.Pointer(&mode))); r == 0 {
		return
	}
	procSetConsoleMode.Call(fd, uintptr(mode|enableVirtualTerminalProcessing))
}
