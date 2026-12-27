package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	api "studio/desktop/localapi"
	"studio/desktop/platform"
	"studio/desktop/profiles"
)

const hostName = "studio.macropad.bridge"

var registryKeys = []string{
	`Software\Google\Chrome\NativeMessagingHosts\` + hostName,
	`Software\Microsoft\Edge\NativeMessagingHosts\` + hostName,
}

func setup(dir, flag string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, "MacroPadStudio.exe")
	ext := filepath.Join(dir, "browser-extension")
	manifest := filepath.Join(dir, "native-host.json")
	start := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "MacroPad Studio.lnk")
	if strings.EqualFold(exe, dest) {
		return errors.New("Dùng Install.cmd hoặc Uninstall.cmd trong thư mục đã giải nén")
	}
	if flag == "--uninstall" {
		if !platform.Question("Gỡ MacroPad Studio và giữ lại cấu hình cá nhân?") {
			return nil
		}
		if err := platform.SetStartup(false); err != nil {
			return err
		}
		for _, name := range registryKeys {
			key, e := registry.OpenKey(registry.CURRENT_USER, name, registry.QUERY_VALUE)
			if errors.Is(e, registry.ErrNotExist) {
				continue
			}
			if e != nil {
				return e
			}
			value, _, e := key.GetStringValue("")
			key.Close()
			if e == nil && strings.EqualFold(value, manifest) {
				if e = registry.DeleteKey(registry.CURRENT_USER, name); e != nil {
					return e
				}
			}
		}
		for _, file := range []string{dest, start, manifest, filepath.Join(dir, "bridge.token"), filepath.Join(dir, "mode"), filepath.Join(ext, "manifest.json"), filepath.Join(ext, "worker.js")} {
			if err = os.Remove(file); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		os.Remove(ext)
		platform.Alert("Đã gỡ ứng dụng. Xóa tiện ích MacroPad Studio khỏi Chrome hoặc Edge nếu còn.")
		return nil
	}
	if err = os.MkdirAll(ext, 0700); err != nil {
		return err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if err = profiles.Write(dest, data); err != nil {
		return err
	}
	if err = profiles.Write(filepath.Join(dir, "mode"), []byte("true")); err != nil {
		return err
	}
	for _, name := range []string{"manifest.json", "worker.js"} {
		content, e := assets.ReadFile("browser-extension/" + name)
		if e != nil {
			return e
		}
		if e = profiles.Write(filepath.Join(ext, name), content); e != nil {
			return e
		}
	}
	raw, err := json.Marshal(map[string]any{"name": hostName, "description": "MacroPad Studio local bridge", "path": dest, "type": "stdio", "allowed_origins": []string{api.Extension}})
	if err != nil {
		return err
	}
	if err = profiles.Write(manifest, raw); err != nil {
		return err
	}
	for _, name := range registryKeys {
		k, _, e := registry.CreateKey(registry.CURRENT_USER, name, registry.SET_VALUE)
		if e != nil {
			return e
		}
		e = k.SetStringValue("", manifest)
		k.Close()
		if e != nil {
			return e
		}
	}
	sys, e := windows.GetSystemDirectory()
	if e != nil {
		return e
	}
	// Static script. No paths are interpolated into PowerShell source.
	ps := exec.Command(filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command",
		`$ErrorActionPreference='Stop';$sh=New-Object -ComObject WScript.Shell;$s=$sh.CreateShortcut($env:MPS_LINK);$s.TargetPath=$env:MPS_EXE;$s.WorkingDirectory=Split-Path -Parent $env:MPS_EXE;$s.Save()`)
	ps.Env = append(os.Environ(), "MPS_LINK="+start, "MPS_EXE="+dest)
	ps.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	if e = ps.Run(); e != nil {
		platform.Alert(fmt.Sprintf("Không tạo được shortcut. Mở thủ công tại %s", dest))
	}
	platform.Open(ext)
	return exec.Command(dest).Start()
}
