package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"studio/desktop/platform"
	"unsafe"
)

const (
	installID  = 101
	firmwareID = 102
	helpID     = 103
	removeID   = 104
)

type choice struct {
	id   uint32
	text string
}

var comctl = windows.NewLazySystemDLL("comctl32.dll")
var user32 = windows.NewLazySystemDLL("user32.dll")

func wide(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }
func ptr(s *uint16) uint64  { return uint64(uintptr(unsafe.Pointer(s))) }
func msg(text string, flags uintptr) uintptr {
	t, s := wide("MacroPad Studio Setup"), wide(text)
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(t)), flags|0x10000)
	runtime.KeepAlive(t)
	runtime.KeepAlive(s)
	return r
}
func warn(text string)     { msg(text, 0x30) }
func info(text string)     { msg(text, 0x40) }
func ask(text string) bool { return msg(text, 0x134) == 6 }
func choose(title, instr, content string, opts []choice) (int, error) {
	proc := comctl.NewProc("TaskDialogIndirect")
	if err := proc.Find(); err != nil {
		return 0, err
	}
	strings := []*uint16{wide(title), wide(instr), wide(content), wide("Windows 10/11 x64  ·  Cài theo tài khoản  ·  V2.0")}
	var buttons []byte
	for _, o := range opts {
		label := wide(o.text)
		strings = append(strings, label)
		buttons = append(buttons, buttonBytes(o.id, ptr(label))...)
	}
	cfg := dialogBytes(ptr(strings[0]), ptr(strings[1]), ptr(strings[2]), uint64(uintptr(unsafe.Pointer(&buttons[0]))), ptr(strings[3]), uint32(len(opts)))
	var result int32
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&result)), 0, 0)
	runtime.KeepAlive(strings)
	runtime.KeepAlive(buttons)
	runtime.KeepAlive(cfg)
	if int32(ret) < 0 {
		return 0, fmt.Errorf("TaskDialog HRESULT 0x%08x", uint32(ret))
	}
	return int(result), nil
}

// Fallback if Windows cannot load Common Controls v6.
func fallback(installed bool) int {
	if ask("Cài hoặc cập nhật MacroPad Studio 2.0? Chọn Yes để cài, No để xem lựa chọn tiếp theo.") {
		return installID
	}
	if ask("Xuất firmware Arduino ra thư mục Documents?") {
		return firmwareID
	}
	if ask("Xem hướng dẫn sử dụng?") {
		return helpID
	}
	if installed && ask("Mở tùy chọn gỡ cài đặt?") {
		return removeID
	}
	return 8
}

func locked() (bool, error) {
	name := wide(`Local\MacroPadStudio2`)
	h, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	runtime.KeepAlive(name)
	if err == nil {
		windows.CloseHandle(h)
		return true, nil
	}
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	return false, err
}

func runPayload(flag string) error {
	// Never close someone else's applications or write while Studio is running.
	active, err := locked()
	if err != nil {
		return err
	}
	if active {
		return fmt.Errorf("Hãy chọn Exit từ biểu tượng MacroPad Studio ở khay hệ thống trước.")
	}
	b, err := studioBytes()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "macropad-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	exe := filepath.Join(tmp, "MacroPadStudio.exe")
	if err = os.WriteFile(exe, b, 0700); err != nil {
		return err
	}
	return exec.Command(exe, flag).Run()
}

func showHelp() {
	info("CÀI LẦN ĐẦU\n\n1. Nếu thiết bị chưa nạp V2.0, chọn Lấy firmware trong bộ cài. Nếu đã nạp, bỏ qua.\n2. Chọn Cài đặt, sau đó mở Chrome: chrome://extensions hoặc Edge: edge://extensions.\n3. Bật Developer mode > Load unpacked. Chọn thư mục bên dưới.\n%LOCALAPPDATA%\\MacroPadStudio\\browser-extension\n4. Trong Studio > Diagnostics, kiểm tra Connected, thử sáu phím ở Test Mode.\n5. Settings: chọn Tự động, bật tự khởi động nếu muốn; lưu cấu hình. Sau kiểm tra, tắt Test Mode.\n\nLần sau chỉ cần cắm USB. Mở Studio từ Start Menu hoặc khay hệ thống. Bấm Lưu thay đổi sau khi sửa profile.")
}

// Browser selection is explicit; no enterprise policy or forced extension install.
func browserPath(edge bool) (string, error) {
	name, rel := "chrome.exe", filepath.Join("Google", "Chrome", "Application", "chrome.exe")
	if edge {
		name, rel = "msedge.exe", filepath.Join("Microsoft", "Edge", "Application", "msedge.exe")
	}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, view := range []uint32{0, registry.WOW64_32KEY, registry.WOW64_64KEY} {
			k, e := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+name, registry.QUERY_VALUE|view)
			if e != nil {
				continue
			}
			v, _, e := k.GetStringValue("")
			k.Close()
			if e == nil && filepath.IsAbs(v) && filepath.Base(v) == name {
				if f, e := os.Stat(v); e == nil && !f.IsDir() {
					return v, nil
				}
			}
		}
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if base := os.Getenv(env); base != "" {
			v := filepath.Join(base, rel)
			if f, e := os.Stat(v); e == nil && !f.IsDir() {
				return v, nil
			}
		}
	}
	return "", fmt.Errorf("Chưa tìm thấy trình duyệt. Mở trang tiện ích bằng tay.")
}

func browserStep(home string) {
	path := filepath.Join(home, "MacroPadStudio", "browser-extension")
	id, err := choose("MacroPad Studio  2.0", "Cài tiện ích trình duyệt một lần",
		"Chọn trình duyệt bạn sử dụng. Bộ cài sẽ mở trang quản lý tiện ích và sao chép đường dẫn thư mục. Bạn bật Developer mode, chọn Load unpacked và dán đường dẫn vào ô thư mục.",
		[]choice{{201, "Google Chrome\nMở trang Extensions và sao chép đường dẫn."}, {202, "Microsoft Edge\nMở trang Extensions và sao chép đường dẫn."}, {203, "Đã cài tiện ích / Làm sau\nChuyển sang kiểm tra thiết bị."}})
	if err == nil && (id == 201 || id == 202) {
		exe, e := browserPath(id == 202)
		if e != nil {
			warn(e.Error())
			showHelp()
			return
		}
		sys, e := windows.GetSystemDirectory()
		copied := false
		if e == nil {
			ps := exec.Command(filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop';Set-Clipboard -Value $env:MPS_EXTENSION`)
			ps.Env = append(os.Environ(), "MPS_EXTENSION="+path)
			ps.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
			copied = ps.Run() == nil
		}
		url := "chrome://extensions"
		if id == 202 {
			url = "edge://extensions"
		}
		if e = exec.Command(exe, url).Start(); e != nil {
			warn("Không mở được trình duyệt. Hãy mở " + url + " bằng tay.")
		}
		if copied {
			info("Đường dẫn đã được sao chép.\nBật Developer mode > Load unpacked > Ctrl+V vào ô đường dẫn thư mục > chọn thư mục.\n\n" + path)
		} else {
			info("Bật Developer mode > Load unpacked, rồi chọn thư mục:\n" + path)
		}
	} else if err != nil {
		showHelp()
		return
	}
	info("BẮT ĐẦU SỬ DỤNG\n\nMở Studio > Diagnostics. Cắm MacroPad và kiểm tra Connected. Test cả 6 phím khi Test Mode đang bật.\nTrong Settings, chọn Tự động và bật tự khởi động nếu muốn. Hãy nhấn Lưu thay đổi khi sửa cấu hình. Tắt Test Mode sau khi xác nhận đúng vị trí phím.\nLần sau, chỉ cần cắm thiết bị.")
}

func main() {
	runtime.LockOSThread()
	mutexName := wide(`Local\MacroPadStudioSetup`)
	m, e := windows.CreateMutex(nil, false, mutexName)
	runtime.KeepAlive(mutexName)
	if e != nil {
		if m != 0 {
			windows.CloseHandle(m)
		}
		warn("Bộ cài đang chạy hoặc không thể tạo phiên cài đặt.")
		return
	}
	defer windows.CloseHandle(m)
	home := os.Getenv("LOCALAPPDATA")
	if home == "" {
		warn("Không tìm được thư mục tài khoản Windows.")
		return
	}
	dest := filepath.Join(home, "MacroPadStudio", "MacroPadStudio.exe")
	for {
		_, err := os.Stat(dest)
		already := err == nil
		if err != nil && !os.IsNotExist(err) {
			warn("Không đọc được trạng thái cài đặt: " + err.Error())
			return
		}
		installLabel := "Cài đặt MacroPad Studio\nCài ứng dụng Windows và cầu nối trình duyệt."
		if already {
			installLabel = "Cài lại / cập nhật\nGiữ cấu hình cá nhân; bật lại Test Mode để kiểm tra."
		}
		opts := []choice{{installID, installLabel}, {firmwareID, "Lấy firmware Arduino\nChỉ dùng khi cần nạp hoặc chỉnh GPIO cho ESP32-C3."}, {helpID, "Hướng dẫn sử dụng\nCách kết nối, cài extension và bắt đầu."}}
		if already {
			opts = append(opts, choice{removeID, "Gỡ cài đặt\nGiữ lại cấu hình cá nhân."})
		}
		id, err := choose("MacroPad Studio  2.0", "Chào mừng đến MacroPad Studio", "Thiết bị đã được nạp firmware? Chọn Cài đặt. Nếu chưa, lấy firmware Arduino trước.", opts)
		if err != nil {
			id = fallback(already)
		}
		switch id {
		case installID:
			if already && !ask("Cài lại MacroPad Studio? Hãy Exit Studio và đóng Chrome/Edge trước. Cấu hình phím sẽ được giữ.") {
				continue
			}
			if err = runPayload("--install"); err != nil {
				warn("Chưa cài xong.\n" + err.Error() + "\nĐóng Studio và trình duyệt, rồi thử lại.")
				continue
			}
			browserStep(home)
			return
		case firmwareID:
			docs, e := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
			if e != nil {
				warn("Không tìm được Documents: " + e.Error())
				continue
			}
			d, e := exportFirmware(docs)
			if e != nil {
				warn("Không xuất được firmware: " + e.Error())
				continue
			}
			if e = platform.Open(d); e != nil {
				warn("Firmware đã lưu tại:\n" + d)
			} else {
				info("Đã xuất firmware và hướng dẫn nạp ra Documents.\n" + d)
			}
		case helpID:
			showHelp()
		case removeID:
			if !already {
				continue
			}
			// The original installer asks for explicit confirmation before removal.
			if !ask("Bạn muốn mở trình gỡ cài đặt? Hãy Exit Studio và đóng các trình duyệt trước.") {
				continue
			}
			if err = runPayload("--uninstall"); err != nil {
				warn("Chưa gỡ xong.\n" + err.Error() + "\nĐóng Studio và Chrome/Edge rồi thử lại.")
			}
		default:
			return
		}
	}
}
