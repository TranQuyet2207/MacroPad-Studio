package platform

import (
	"errors"
	"fmt"
	w "golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	cx "studio/desktop/context"
	"studio/desktop/profiles"
	"sync"
	"unicode/utf16"
	"unsafe"
)

var user = w.NewLazySystemDLL("user32.dll")
var shell = w.NewLazySystemDLL("shell32.dll")

func wide(s string) *uint16 { p, _ := w.UTF16PtrFromString(s); return p }

//go:uintptrescapes
func ui(n string, a ...uintptr) uintptr { v, _, _ := user.NewProc(n).Call(a...); return v }
func Question(s string) bool {
	msg, title := wide(s), wide("MacroPad Studio")
	v, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10000|0x100|0x34)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(title)
	return v == 6
}
func Alert(s string) {
	msg, title := wide(s), wide("MacroPad Studio")
	ui("MessageBoxW", 0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10010)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(title)
}

var singleton w.Handle

func Single() bool {
	var e error
	singleton, e = w.CreateMutex(nil, false, wide(`Local\MacroPadStudio2`))
	return e == nil
}
func window(h w.HWND) cx.Window {
	var pid uint32
	var class [256]uint16
	info := cx.Window{Handle: uintptr(h)}
	if h == 0 {
		return info
	}
	w.GetClassName(h, &class[0], 256)
	info.Class = w.UTF16ToString(class[:])
	w.GetWindowThreadProcessId(h, &pid)
	p, e := w.OpenProcess(w.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if e != nil {
		return info
	}
	defer w.CloseHandle(p)
	var buf [2048]uint16
	n := uint32(len(buf))
	if w.QueryFullProcessImageName(p, 0, &buf[0], &n) == nil {
		info.Exe = strings.ToLower(filepath.Base(w.UTF16ToString(buf[:n])))
	}
	return info
}
func Foreground() cx.Window { return window(w.GetForegroundWindow()) }

var enumMu sync.Mutex
var blocked bool
var enumCallback = w.NewCallback(func(h, l uintptr) uintptr {
	if ui("IsWindowVisible", h) == 0 && ui("IsIconic", h) == 0 {
		return 1
	}
	x := window(w.HWND(h))
	// Do not discard minimized, cloaked, untitled, owned or inaccessible windows.
	if x.Desktop() || x.Exe == "explorer.exe" && (x.Class == "Shell_TrayWnd" || x.Class == "Shell_SecondaryTrayWnd") {
		return 1
	}
	blocked = true
	return 0
})

func empty() bool {
	enumMu.Lock()
	defer enumMu.Unlock()
	blocked = false
	err := w.EnumWindows(enumCallback, nil)
	return err == nil && !blocked
}
func System(x cx.Window, valid func() bool) error {
	if !valid() || Foreground() != x {
		return errors.New("focus changed")
	}
	switch cx.System(x, x.Desktop() && empty()) {
	case "tab":
		return chord(profiles.Chord("Ctrl+W"))
	case "close":
		if ui("PostMessageW", x.Handle, 0x10, 0, 0) == 0 {
			return errors.New("WM_CLOSE blocked")
		}
		return nil
	case "confirm":
		if Question("Không phát hiện cửa sổ làm việc. Bạn muốn tắt máy tính?") && valid() && Foreground() == x && empty() {
			sys, e := w.GetSystemDirectory()
			if e != nil {
				return e
			}
			cmd := exec.Command(filepath.Join(sys, "shutdown.exe"), "/s", "/t", "0")
			cmd.SysProcAttr = &w.SysProcAttr{HideWindow: true}
			return cmd.Run()
		}
	}
	return errors.New("SW1 blocked")
}

// INPUT on Windows amd64 has a 32-byte union after the aligned type.
type input struct {
	Kind, Pad         uint32
	VK, Scan          uint16
	Flags, Time, Pad2 uint32
	Extra, Tail       uintptr
}

func send(batch []input) error {
	if len(batch) == 0 {
		return errors.New("empty input")
	}
	proc := user.NewProc("SendInput")
	n, _, _ := proc.Call(uintptr(len(batch)), uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(input{}))
	runtime.KeepAlive(batch)
	if int(n) != len(batch) {
		for i := int(n) - 1; i >= 0; i-- {
			k := batch[i]
			if k.Flags&2 == 0 {
				k.Flags |= 2
				proc.Call(1, uintptr(unsafe.Pointer(&k)), unsafe.Sizeof(k))
				runtime.KeepAlive(&k)
			}
		}
		return errors.New("SendInput blocked or incomplete")
	}
	return nil
}
func chord(keys []byte) error {
	if len(keys) == 0 {
		return errors.New("invalid chord")
	}
	var a []input
	for _, mod := range []uintptr{16, 17, 18, 91, 92} {
		if ui("GetAsyncKeyState", mod)&0x8000 != 0 {
			return errors.New("release modifiers")
		}
	}
	for _, v := range keys {
		var flags uint32
		if v >= 33 && v <= 46 || v >= 0xad || v == 91 {
			flags = 1
		}
		a = append(a, input{Kind: 1, VK: uint16(v), Flags: flags})
	}
	for i := len(a) - 1; i >= 0; i-- {
		k := a[i]
		k.Flags |= 2
		a = append(a, k)
	}
	return send(a)
}
func Open(v string) error {
	p := wide(v)
	n, _, _ := shell.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(p)
	if n <= 32 {
		return fmt.Errorf("ShellExecute %d", n)
	}
	return nil
}
func Execute(s profiles.Step, valid func() bool) error {
	if !profiles.Valid(s) || !valid() {
		return errors.New("cancelled")
	}
	switch s.Type {
	case "key":
		return chord(profiles.Chord(s.Value))
	case "text":
		for _, r := range s.Value {
			if !valid() {
				return errors.New("cancelled")
			}
			var batch []input
			for _, u := range utf16.Encode([]rune{r}) {
				batch = append(batch, input{Kind: 1, Scan: u, Flags: 4}, input{Kind: 1, Scan: u, Flags: 6})
			}
			if e := send(batch); e != nil {
				return e
			}
		}
		return nil
	case "lock":
		if ui("LockWorkStation") == 0 {
			return errors.New("lock failed")
		}
		return nil
	case "website":
		return Open(s.Value)
	case "folder", "app", "file":
		f, e := os.Stat(s.Value)
		if e != nil || f.IsDir() != (s.Type == "folder") {
			return errors.New("invalid path")
		}
		if s.Type == "app" {
			if !Question("Mở chương trình này?\n"+s.Value) || !valid() {
				return errors.New("cancelled")
			}
			cmd := exec.Command(s.Value)
			if e := cmd.Start(); e != nil {
				return e
			}
			go cmd.Wait()
			return nil
		}
		return Open(s.Value)
	}
	if v := map[string]byte{"mute": 0xad, "volDown": 0xae, "volUp": 0xaf, "next": 0xb0, "previous": 0xb1, "play": 0xb3}[s.Type]; v != 0 {
		return chord([]byte{v})
	}
	return chord(profiles.Chord(map[string]string{"screenshot": "Win+PrintScreen", "desktop": "Win+D", "taskManager": "Ctrl+Shift+Escape", "explorer": "Win+E"}[s.Type]))
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func Startup() bool {
	k, e := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	_, _, e = k.GetStringValue("MacroPadStudio")
	return e == nil
}
func SetStartup(b bool) error {
	k, _, e := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if !b {
		if !Startup() {
			return nil
		}
		return k.DeleteValue("MacroPadStudio")
	}
	path, e := os.Executable()
	if e != nil {
		return e
	}
	return k.SetStringValue("MacroPadStudio", `"`+path+`" --background`)
}
