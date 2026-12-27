package context

import (
	"strings"
	"studio/desktop/profiles"
	"time"
)

type Window struct {
	Handle     uintptr
	Exe, Class string
}

func (w Window) Browser() bool { return w.Exe == "chrome.exe" || w.Exe == "msedge.exe" }
func (w Window) Desktop() bool {
	return w.Exe == "explorer.exe" && (w.Class == "Progman" || w.Class == "WorkerW")
}

type Tab struct {
	Browser, Origin, Path string
	Window, ID            int
	Handle                uintptr
	At                    time.Time
}

func (t Tab) Live(w Window, now time.Time) bool {
	return w.Browser() && w.Handle != 0 && t.Handle == w.Handle && t.Browser == w.Exe && now.Sub(t.At) < 1500*time.Millisecond && !now.Before(t.At)
}
func Select(c profiles.Config, w Window, t Tab, now time.Time) string {
	if c.Locked != "" && c.Find(c.Locked) != nil {
		return c.Locked
	}
	id, best := "default", 0
	if w.Browser() {
		id = "browser"
		if !t.Live(w, now) {
			return id
		}
	}
	host := strings.Split(strings.TrimPrefix(strings.TrimPrefix(t.Origin, "https://"), "http://"), ":")[0]
	for _, p := range c.Profiles {
		for _, r := range p.Rules {
			kind, v, _ := strings.Cut(r, ":")
			score := 0
			switch kind {
			case "app":
				if strings.EqualFold(w.Exe, v) && !w.Desktop() {
					score = 1
				}
			case "domain":
				if w.Browser() && (host == v || strings.HasSuffix(host, "."+v)) {
					score = 10 + len(v)
				}
			case "url":
				if w.Browser() && strings.HasPrefix(t.Origin+t.Path, v) {
					score = 1000 + len(v)
				}
			}
			if score > best {
				best = score
				id = p.ID
			}
		}
	}
	return id
}
func System(w Window, empty bool) string {
	if w.Handle == 0 || w.Exe == "" || w.Class == "" {
		return ""
	}
	if w.Desktop() {
		if empty {
			return "confirm"
		}
		return ""
	}
	switch w.Class {
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "#32770", "Progman", "WorkerW", "Windows.UI.Core.CoreWindow":
		return ""
	}
	if w.Browser() {
		if strings.HasPrefix(w.Class, "Chrome_WidgetWin_") {
			return "tab"
		}
		return ""
	}
	if w.Exe == "explorer.exe" && w.Class != "CabinetWClass" {
		return ""
	}
	return "close"
}
