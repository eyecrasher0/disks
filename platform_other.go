//go:build !windows

package main

import "os"

func enableColor(uintptr) bool { return true }

func isAdmin() bool { return os.Geteuid() == 0 }

func systemLanguage() string { return "en" }

func ownConsole() bool { return false }
