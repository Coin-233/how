package main

import (
	"math/rand"
	"syscall"
	"unsafe"
)

func main() {
	u := syscall.NewLazyDLL("user32.dll")
	fwe := u.NewProc("FindWindowExW")
	s := func(str string) uintptr { p, _ := syscall.UTF16PtrFromString(str); return uintptr(unsafe.Pointer(p)) }

	var lv uintptr
	if p, _, _ := u.NewProc("FindWindowW").Call(s("Progman"), 0); p != 0 {
		d, _, _ := fwe.Call(p, 0, s("SHELLDLL_DefView"), 0)
		lv, _, _ = fwe.Call(d, 0, s("SysListView32"), 0)
	}
	if lv == 0 {
		u.NewProc("EnumWindows").Call(syscall.NewCallback(func(h, _ uintptr) uintptr {
			if d, _, _ := fwe.Call(h, 0, s("SHELLDLL_DefView"), 0); d != 0 {
				if l, _, _ := fwe.Call(d, 0, s("SysListView32"), 0); l != 0 {
					lv = l
					return 0
				}
			}
			return 1
		}), 0)
	}
	if lv == 0 {
		return
	}

	gl, sl := u.NewProc("GetWindowLongPtrW"), u.NewProc("SetWindowLongPtrW")
	if gl.Find() != nil {
		gl, sl = u.NewProc("GetWindowLongW"), u.NewProc("SetWindowLongW")
	}

	gwl := ^uintptr(15)
	if style, _, _ := gl.Call(lv, gwl); style&0x0100 != 0 {
		sl.Call(lv, gwl, style&^0x0100)
	}

	sm := u.NewProc("SendMessageW")
	mx, _, _ := u.NewProc("GetSystemMetrics").Call(0)
	my, _, _ := u.NewProc("GetSystemMetrics").Call(1)
	if mx <= 80 || my <= 80 {
		return
	}

	c, _, _ := sm.Call(lv, 0x1004, 0, 0)
	for i := uintptr(0); i < c; i++ {
		x, y := rand.Intn(int(mx)-80), rand.Intn(int(my)-80)
		sm.Call(lv, 0x100F, i, uintptr((y<<16)|(x&0xFFFF)))
	}
}