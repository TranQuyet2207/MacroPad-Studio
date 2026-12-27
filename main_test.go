package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	cx "studio/desktop/context"
	"studio/desktop/device"
	"studio/desktop/engine"
	api "studio/desktop/localapi"
	p "studio/desktop/profiles"
	"testing"
	"time"
)

func config(t *testing.T) p.Config {
	c, e := p.Decode(defaults)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestSwitch(t *testing.T) {
	c := config(t)
	now := time.Now()
	chrome := cx.Window{Exe: "chrome.exe", Handle: 1}
	edge := cx.Window{Exe: "msedge.exe", Handle: 2}
	tab := cx.Tab{Browser: "chrome.exe", Origin: "https://chatgpt.com", Path: "/", Handle: 1, At: now}
	expect := func(w cx.Window, id string) {
		t.Helper()
		if got := cx.Select(c, w, tab, now); got != id {
			t.Fatal(got, id)
		}
	}
	expect(chrome, "chatgpt")
	tab.ID++
	tab.Origin = "https://www.tinkercad.com"
	expect(chrome, "tinkercad")
	expect(cx.Window{Exe: "Fusion360.exe"}, "fusion")
	expect(edge, "browser")
	expect(cx.Window{Exe: "chrome.exe", Handle: 3}, "browser")
	tab.Origin = "https://evilchatgpt.com"
	expect(chrome, "browser")
	tab.Origin = "https://chatgpt.com"
	tab.Path = "/c/1"
	c.Find("dev").Rules = append(c.Find("dev").Rules, "url:https://chatgpt.com/c/")
	expect(chrome, "dev")
	tab.At = now.Add(-2 * time.Second)
	expect(chrome, "browser")
	tab.At = now
	tab.Path = "/"
	c.Locked = "youtube"
	expect(chrome, "youtube")
	c.Locked = ""
	c.Profiles = append(c.Profiles[:2], c.Profiles[3:]...)
	expect(chrome, "browser")
	c.Find("vscode").Rules = append(c.Find("vscode").Rules, "app:chrome.exe")
	expect(chrome, "vscode")
	expect(cx.Window{Exe: "matlab.exe"}, "default")
}
func TestSW1Policy(t *testing.T) {
	for _, test := range []struct {
		exe, cls string
		empty    bool
		want     string
	}{
		{"chrome.exe", "Chrome_WidgetWin_1", false, "tab"}, {"msedge.exe", "Chrome_WidgetWin_1", false, "tab"},
		{"app.exe", "Normal", false, "close"}, {"explorer.exe", "CabinetWClass", true, "close"},
		{"explorer.exe", "Progman", false, ""}, {"explorer.exe", "WorkerW", true, "confirm"},
		{"explorer.exe", "Shell_TrayWnd", true, ""}, {"", "Progman", true, ""}, {"app.exe", "#32770", false, ""},
	} {
		w := cx.Window{Exe: test.exe, Class: test.cls, Handle: 1}
		if cx.System(w, test.empty) != test.want {
			t.Error(test)
		}
	}
}
func TestProtocol(t *testing.T) {
	now := time.Now()
	s := device.Session{Token: "abc"}
	parse := func(l string, valid bool, kind string) {
		t.Helper()
		v, e := s.Parse(l, now)
		if (e == nil) != valid || v.Kind != kind {
			t.Fatal(l, e, v)
		}
	}
	parse("KEY abc 1 1 DOWN 0", true, "")
	parse("MPS2 READY abc 2.0 0", true, "")
	parse("KEY old 1 1 DOWN 0", true, "")
	parse("KEY abc 1 1 HOLD 2001", false, "")
	parse("KEY abc 1 1 DOWN 0", true, "DOWN")
	parse("KEY abc 1 1 DOWN 0", false, "")
	parse("KEY abc 2 1 HOLD 1999", false, "")
	parse("KEY abc 2 1 HOLD 2000", true, "HOLD")
	parse("KEY abc 3 1 UP 2050", true, "UP")
	parse("KEY abc 5 6 DOWN 0", false, "")
	parse("MPS2 READY abc 2.0 5", false, "")
	now = now.Add(4 * time.Second)
	parse("KEY abc 4 2 DOWN 0", false, "")
}
func TestGestures(t *testing.T) {
	c := config(t)
	pr := c.Find("default")
	var g engine.Gestures
	now := time.Now()
	f := func(k int, kind string, ms uint32, want string) {
		t.Helper()
		a := g.Feed(device.Event{Key: k, Kind: kind, MS: ms}, pr, now)
		got := ""
		for _, x := range a {
			if x.System {
				got += "system"
			} else {
				got += x.Steps[0].Type
			}
		}
		if got != want {
			t.Fatal(k, kind, ms, got, want)
		}
	}
	f(1, "HOLD", 2300, "")
	f(1, "DOWN", 0, "")
	f(1, "HOLD", 1999, "")
	f(1, "HOLD", 2000, "system")
	f(1, "HOLD", 3000, "")
	f(1, "UP", 4000, "")
	f(1, "DOWN", 0, "")
	g = engine.Gestures{}
	f(1, "HOLD", 2100, "")
	f(2, "DOWN", 0, "key")
	f(3, "DOWN", 0, "key")
	f(2, "UP", 50, "")
	f(3, "UP", 50, "")
	pr.Keys[0].Double = []p.Step{{Type: "play"}}
	pr.Keys[0].Long = []p.Step{{Type: "mute"}}
	f(2, "DOWN", 0, "")
	f(2, "UP", 70, "")
	now = now.Add(210 * time.Millisecond)
	f(2, "DOWN", 0, "")
	f(2, "UP", 40, "play")
	f(2, "DOWN", 0, "")
	f(2, "TICK", 600, "mute")
	f(2, "TICK", 900, "")
	f(2, "UP", 1000, "")
	f(2, "DOWN", 0, "")
	f(2, "UP", 100, "")
	if len(g.Flush(now.Add(259*time.Millisecond))) != 0 || len(g.Flush(now.Add(260*time.Millisecond))) != 1 {
		t.Fatal("double timing")
	}
	pr.Keys[4].RepeatMS = 150
	f(6, "DOWN", 0, "volUp")
	f(6, "TICK", 500, "")
	f(6, "TICK", 600, "volUp")
	f(6, "TICK", 660, "")
	f(6, "TICK", 800, "volUp")
	f(6, "UP", 850, "")
}
func TestValidation(t *testing.T) {
	for _, v := range []p.Step{{Type: "shutdown"}, {Type: "eval"}, {Type: "key", Value: "Ctrl+Ctrl+A"}, {Type: "key", Value: "Win+R"}, {Type: "app", Value: "cmd.exe"}, {Type: "app", Value: `C:\Windows\System32\cmd.exe`}, {Type: "website", Value: "javascript:alert(1)"}, {Type: "file", Value: `C:\temp\a.cmd`}, {Type: "delay", Value: "10001"}} {
		if p.Valid(v) {
			t.Error(v)
		}
	}
	for _, v := range []p.Step{{Type: "app", Value: `C:\Apps\Editor.exe`}, {Type: "folder", Value: `C:\Users\Work`}, {Type: "key", Value: "Win+Shift+S"}, {Type: "text", Value: "Thử gõ"}, {Type: "delay", Value: "10000"}} {
		if !p.Valid(v) {
			t.Error(v)
		}
	}
	for _, r := range []string{"domain:*.com", "url:https://a.com/x?sid", "app:cmd.exe arg"} {
		if p.Rule(r) {
			t.Error(r)
		}
	}
	c := config(t)
	c.Profiles[0].Keys = append(c.Profiles[0].Keys, c.Profiles[0].Keys[0])
	if c.Validate() == nil {
		t.Fatal("SW1 override")
	}
	for _, b := range []string{"{}", string(defaults) + "{}", strings.Replace(string(defaults), "{", `{"Unexpected":1,`, 1)} {
		if _, e := p.Decode([]byte(b)); e == nil {
			t.Fatal("invalid config")
		}
	}
}
func TestStorageAndSafety(t *testing.T) {
	s := &studio{cfg: config(t), dir: t.TempDir(), queue: make(chan job, 10), reset: make(chan struct{}, 1)}
	s.Test = true
	s.link("COM8", "ready")
	for k := 1; k <= 6; k++ {
		s.receive(device.Event{Key: k, Kind: "DOWN"})
		if !s.Down[k-1] {
			t.Fatal("highlight")
		}
	}
	s.receive(device.Event{Key: 1, Kind: "HOLD", MS: 2000})
	if _, e := s.call("/test", []byte(`[{"Type":"key","Value":"Alt+F4"}]`)); e != nil {
		t.Fatal(e)
	}
	if len(s.queue) != 0 {
		t.Fatal("unsafe in test mode")
	}
	s.link("", "disconnected")
	if s.Down != [6]bool{} {
		t.Fatal("stale press")
	}
	for i := 0; i < 2; i++ {
		c := s.cfg
		c.Locked = []string{"youtube", "dev"}[i]
		b, _ := json.Marshal(map[string]any{"Config": c, "Revision": i})
		if _, e := s.call("/save", b); e != nil {
			t.Fatal(e)
		}
		if _, e := s.call("/save", b); e == nil {
			t.Fatal("stale save")
		}
	}
	for path, id := range map[string]string{"config.json": "dev", "config.json.bak": "youtube"} {
		data, _ := os.ReadFile(filepath.Join(s.dir, path))
		c, e := p.Decode(data)
		if e != nil || c.Locked != id {
			t.Fatal("disk", e)
		}
	}
}
func TestHTTPIsolation(t *testing.T) {
	f, _ := fs.Sub(assets, "web")
	server := api.API{UI: "a", Bridge: "b", Files: f, Call: func(path string, b []byte) (any, error) { return true, nil }}
	for _, q := range []struct {
		path, host, origin, token string
		status                    int
	}{
		{"/state", api.Addr, api.Origin, "a", 200}, {"/bridge", api.Addr, "", "b", 200}, {"/bridge", api.Addr, api.Origin, "a", 403},
		{"/state", api.Addr, "https://outside.example", "a", 403}, {"/state", "spoof", api.Origin, "a", 403}, {"/state", api.Addr, api.Origin, "b", 403}, {"/state", api.Addr, api.Origin, "", 403},
	} {
		r := httptest.NewRequest("POST", api.Origin+q.path, strings.NewReader("{}"))
		r.Host = q.host
		r.Header.Set("Authorization", "Bearer "+q.token)
		r.Header.Set("Origin", q.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		if w.Code != q.status {
			t.Error(fmt.Sprint(q), w.Code)
		}
	}
}
func TestReconnectGuards(t *testing.T) {
	s := &studio{cfg: config(t), dir: t.TempDir(), queue: make(chan job, 2), reset: make(chan struct{}, 1)}
	s.w = cx.Window{Handle: 1, Exe: "code.exe"}
	s.Paused = true
	s.push([]engine.Action{{System: true}})
	if len(s.queue) != 0 {
		t.Fatal("paused")
	}
	s.Paused = false
	s.Test = true
	s.push([]engine.Action{{System: true}})
	if len(s.queue) != 0 {
		t.Fatal("test")
	}
	s.Test = false
	s.push([]engine.Action{{System: true}})
	j := <-s.queue
	s.reconnect()
	if s.gen == j.gen || s.Port != "" {
		t.Fatal("stale job after unplug")
	}
}

func TestFirmwareToHost(t *testing.T) {
	c := config(t)
	pr := c.Find("default")
	data, e := os.ReadFile("tests/mps2.txt")
	if e != nil {
		t.Fatal(e)
	}
	var g engine.Gestures
	now := time.Now()
	s := device.Session{Token: "0123456789abcdef0123456789abcdef"}
	var actions []engine.Action
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		ev, err := s.Parse(line, now)
		if err != nil {
			t.Fatal(err, line)
		}
		if ev.Key != 0 {
			actions = append(actions, g.Feed(ev, pr, now)...)
		}
	}
	if !s.Ready || len(actions) != 2 || actions[0].Steps[0].Value != "Ctrl+V" || !actions[1].System {
		t.Fatalf("unexpected trace %+v", actions)
	}
}
