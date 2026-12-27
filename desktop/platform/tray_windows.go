package platform

import (
	w "golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

type point struct{ x, y int32 }
type message struct {
	hwnd    uintptr
	msg     uint32
	wp, lp  uintptr
	time    uint32
	point   point
	private uint32
}
type windowClass struct {
	size, style                   uint32
	proc                          uintptr
	classExtra, windowExtra       int32
	instance, icon, cursor, brush uintptr
	menu, name                    *uint16
	small                         uintptr
}
type notifyData struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                w.GUID
	balloon             uintptr
}

func Tray(labels func() []string, click func(int)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var data notifyData
	notify := func(n uintptr) uintptr {
		r, _, _ := shell.NewProc("Shell_NotifyIconW").Call(n, uintptr(unsafe.Pointer(&data)))
		return r
	}
	restartName := wide("TaskbarCreated")
	restart := ui("RegisterWindowMessageW", uintptr(unsafe.Pointer(restartName)))
	runtime.KeepAlive(restartName)
	callback := w.NewCallback(func(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
		switch msg {
		case 0x8012:
			if lp == 0x203 {
				go click(1)
			}
			if lp == 0x205 {
				menu := ui("CreatePopupMenu")
				defer ui("DestroyMenu", menu)
				for i, s := range labels() {
					flag := uintptr(0)
					if i == 1 {
						flag = 1
					}
					p := wide(s)
					ui("AppendMenuW", menu, flag, uintptr(i+1), uintptr(unsafe.Pointer(p)))
					runtime.KeepAlive(p)
				}
				var pos point
				ui("GetCursorPos", uintptr(unsafe.Pointer(&pos)))
				ui("SetForegroundWindow", hwnd)
				v := ui("TrackPopupMenu", menu, 0x102, uintptr(pos.x), uintptr(pos.y), 0, hwnd, 0)
				ui("PostMessageW", hwnd, 0, 0, 0)
				if v == 7 {
					ui("DestroyWindow", hwnd)
				} else if v != 0 {
					go click(int(v))
				}
			}
			return 0
		case 2:
			notify(2)
			ui("PostQuitMessage", 0)
			return 0
		}
		if restart != 0 && uintptr(msg) == restart {
			notify(0)
			return 0
		}
		return ui("DefWindowProcW", hwnd, uintptr(msg), wp, lp)
	})
	inst, _, _ := w.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	wc := windowClass{proc: callback, instance: inst, name: wide("MacroPadStudioWindow")}
	wc.size = uint32(unsafe.Sizeof(wc))
	if ui("RegisterClassExW", uintptr(unsafe.Pointer(&wc))) == 0 {
		Alert("Tray registration failed")
		return
	}
	h := ui("CreateWindowExW", 0, uintptr(unsafe.Pointer(wc.name)), uintptr(unsafe.Pointer(wc.name)), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	runtime.KeepAlive(wc)
	if h == 0 {
		Alert("Tray window failed")
		return
	}
	data = notifyData{size: uint32(unsafe.Sizeof(data)), hwnd: h, id: 1, flags: 7, callback: 0x8012, icon: ui("LoadIconW", inst, 1)}
	if data.icon == 0 {
		data.icon = ui("LoadIconW", 0, 32512)
	}
	tip, _ := w.UTF16FromString("MacroPad Studio · 2.0")
	copy(data.tip[:], tip)
	if notify(0) == 0 {
		Alert("No tray icon")
		return
	}
	var m message
	for int32(ui("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		ui("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		ui("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
