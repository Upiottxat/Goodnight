//go:build windows

package main

import "syscall"

const (
	vkF11           = 0x7A
	keyeventfKeyUp  = 0x0002
)

func enterFullscreen() {
	user32 := syscall.NewLazyDLL("user32.dll")
	keybdEvent := user32.NewProc("keybd_event")
	keybdEvent.Call(uintptr(vkF11), 0, 0, 0)
	keybdEvent.Call(uintptr(vkF11), 0, uintptr(keyeventfKeyUp), 0)
}
