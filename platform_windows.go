package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
)

// enableColor turns on escape sequences in the Windows console.
func enableColor(fd uintptr) bool {
	const virtualTerminal = 4
	var mode uint32
	if syscall.GetConsoleMode(syscall.Handle(fd), &mode) != nil {
		return false
	}
	ok, _, _ := kernel32.NewProc("SetConsoleMode").Call(fd, uintptr(mode|virtualTerminal))
	return ok != 0
}

func isAdmin() bool {
	r, _, _ := shell32.NewProc("IsUserAnAdmin").Call()
	return r != 0
}

func systemLanguage() string {
	const russianID = 0x19
	id, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == russianID {
		return "ru"
	}
	return "en"
}

// ownConsole reports that the program was started by double click: its window
// closes together with it.
func ownConsole() bool {
	var pids [2]uint32
	n, _, _ := kernel32.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&pids[0])), 2)
	return n == 1
}
