package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	cx "studio/desktop/context"
	"studio/desktop/device"
	"studio/desktop/engine"
	api "studio/desktop/localapi"
	oswin "studio/desktop/platform"
	p "studio/desktop/profiles"
	"sync"
	"time"
)

//go:embed web browser-extension
var assets embed.FS

//go:embed profiles/default.json
var defaults []byte

type status struct {
	Port, Active, Exe, Domain, Last, Locked string
	Paused, Test, Extension, Startup        bool
	Down                                    [6]bool
	Flash                                   [6]int
	Revision                                uint64
	Log                                     []string
}
type job struct {
	gen     uint64
	w       cx.Window
	a       engine.Action
	created time.Time
}
type studio struct {
	sync.Mutex
	status
	cfg     p.Config
	dir     string
	w       cx.Window
	tab     cx.Tab
	gesture engine.Gestures
	gen     uint64
	queue   chan job
	reset   chan struct{}
	extAt   time.Time
	pulse   [6]time.Time
}

func (s *studio) log(v string) {
	if len(s.Log) > 0 && strings.HasSuffix(s.Log[0], "  "+v) {
		return
	}
	s.Log = append([]string{time.Now().Format("15:04:05") + "  " + v}, s.Log...)
	if len(s.Log) > 60 {
		s.Log = s.Log[:60]
	}
}
func (s *studio) cancel() { s.gen++; s.gesture = engine.Gestures{} }
func (s *studio) reconnect() {
	s.cancel()
	s.Port = ""
	s.Down = [6]bool{}
	select {
	case s.reset <- struct{}{}:
	default:
	}
}
func (s *studio) link(port, reason string) {
	s.Lock()
	defer s.Unlock()
	s.cancel()
	s.Port = port
	s.Down = [6]bool{}
	s.log(strings.TrimSpace(port + " " + reason))
}
func (s *studio) refresh(now time.Time) {
	w := oswin.Foreground()
	if w.Exe == "macropadstudio.exe" && w.Class == "#32770" {
		return
	}
	if w != s.w {
		s.cancel()
		s.w = w
		s.tab = cx.Tab{}
	}
	if !s.tab.Live(w, now) {
		if s.tab.Handle != 0 {
			s.cancel()
		}
		s.tab = cx.Tab{}
	}
	a := cx.Select(s.cfg, w, s.tab, now)
	if a != s.Active {
		s.cancel()
		s.Active = a
	}
	s.Exe = w.Exe
	if w.Desktop() {
		s.Exe = "Desktop"
	}
	s.Domain = ""
	if u, e := url.Parse(s.tab.Origin); e == nil {
		s.Domain = u.Hostname()
	}
	s.Extension = !s.extAt.IsZero() && now.Sub(s.extAt) < 1500*time.Millisecond
	s.Locked = s.cfg.Locked
}
func (s *studio) push(actions []engine.Action) {
	if s.Test || s.Paused || s.w.Handle == 0 || s.w.Exe == "" {
		return
	}
	for _, a := range actions {
		if !a.System && len(a.Steps) == 0 {
			continue
		}
		select {
		case s.queue <- job{s.gen, s.w, a, time.Now()}:
		default:
			s.log("Bỏ qua thao tác do hàng đợi đầy")
		}
	}
}
func (s *studio) receive(e device.Event) {
	s.Lock()
	defer s.Unlock()
	if s.Port == "" {
		return
	}
	now := time.Now()
	s.refresh(now)
	i := e.Key - 1
	if e.Kind == "DOWN" {
		s.Down[i] = true
		s.pulse[i] = now
	}
	if e.Kind == "UP" {
		s.Down[i] = false
	}
	if e.Kind != "TICK" {
		s.Last = fmt.Sprintf("SW%d · %s · %d ms", e.Key, e.Kind, e.MS)
		if s.Test {
			s.log(s.Last)
		}
	}
	if s.Test || s.Paused {
		return
	}
	s.push(s.gesture.Feed(e, s.cfg.Find(s.Active), now))
}
func (s *studio) run() {
	for j := range s.queue {
		valid := func() bool {
			s.Lock()
			defer s.Unlock()
			return j.gen == s.gen && !s.Paused && !s.Test && oswin.Foreground() == j.w
		}
		if time.Since(j.created) > 300*time.Millisecond || !valid() {
			continue
		}
		var err error
		if j.a.System {
			err = oswin.System(j.w, valid)
		} else {
			for _, step := range j.a.Steps {
				if !valid() {
					break
				}
				if step.Type == "delay" {
					ms, _ := strconv.Atoi(step.Value)
					for ms > 0 && valid() {
						n := min(20, ms)
						time.Sleep(time.Duration(n) * time.Millisecond)
						ms -= n
					}
					continue
				}
				err = oswin.Execute(step, valid)
				if err != nil {
					break
				}
			}
		}
		if err != nil {
			s.Lock()
			s.log("Đã chặn hoặc gián đoạn thao tác · kiểm tra focus, quyền và đường dẫn")
			s.Unlock()
		}
	}
}
func (s *studio) save(c p.Config) error {
	if e := c.Validate(); e != nil {
		return e
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil || len(b) > 512*1024 {
		return errors.New("Cấu hình vượt 512 KiB")
	}
	path := filepath.Join(s.dir, "config.json")
	if old, err := os.ReadFile(path); err == nil {
		if _, err = p.Decode(old); err == nil {
			if e = p.Write(path+".bak", old); e != nil {
				return e
			}
		}
	}
	if e = p.Write(path, b); e != nil {
		return e
	}
	s.cancel()
	if c.Port != s.cfg.Port {
		s.reconnect()
	}
	s.cfg = c
	s.Revision++
	s.refresh(time.Now())
	return nil
}
func (s *studio) toggleAuto() error {
	c := s.cfg
	if c.Locked == "" {
		c.Locked = s.Active
	} else {
		c.Locked = ""
	}
	return s.save(c)
}
func (s *studio) call(path string, data []byte) (any, error) {
	s.Lock()
	defer s.Unlock()
	now := time.Now()
	s.refresh(now)
	bad := errors.New("Yêu cầu không hợp lệ")
	switch path {
	case "/bridge":
		var t cx.Tab
		if json.Unmarshal(data, &t) != nil || t.Browser != "chrome.exe" && t.Browser != "msedge.exe" || len(t.Path) > 1024 || strings.ContainsAny(t.Path, "?#") {
			return nil, bad
		}
		if t.Origin != "" {
			u, e := url.Parse(t.Origin)
			if e != nil || !p.Domain(u.Hostname()) || u.Scheme != "https" && u.Scheme != "http" || u.User != nil || u.Host == "" || t.Origin != u.Scheme+"://"+u.Host || !strings.HasPrefix(t.Path, "/") {
				return nil, bad
			}
		}
		s.extAt = now
		if s.w.Exe == t.Browser {
			if t.Window <= 0 || t.ID <= 0 {
				t = cx.Tab{}
			} else {
				t.Handle = s.w.Handle
				t.At = now
			}
			if s.tab.ID != t.ID || s.tab.Window != t.Window || s.tab.Path != t.Path || s.tab.Origin != t.Origin {
				s.cancel()
			}
			s.tab = t
			s.refresh(now)
		}
	case "/state":
		for i, t := range s.pulse {
			s.Flash[i] = max(0, 180-int(now.Sub(t).Milliseconds()))
		}
		v := s.status
		v.Log = append([]string{}, s.Log...)
		return v, nil
	case "/config":
		return map[string]any{"Config": s.cfg, "Revision": s.Revision}, nil
	case "/validate":
		return p.Decode(data)
	case "/defaults":
		return json.RawMessage(defaults), nil
	case "/save":
		var q struct {
			Revision uint64
			Config   json.RawMessage
		}
		if json.Unmarshal(data, &q) != nil || s.Revision != q.Revision {
			return nil, errors.New("Cấu hình đã thay đổi. Tải lại trước khi lưu")
		}
		c, e := p.Decode(q.Config)
		if e != nil {
			return nil, e
		}
		if e = s.save(c); e != nil {
			return nil, e
		}
		return s.Revision, nil
	case "/test":
		var a []p.Step
		if json.Unmarshal(data, &a) != nil || !p.Steps(a) || len(a) == 0 {
			return nil, bad
		}
		if s.Test || s.Paused {
			s.log(fmt.Sprintf("Kiểm tra hợp lệ · %d bước · không gửi lệnh", len(a)))
			return "Đã kiểm tra cú pháp. Không gửi lệnh trong chế độ an toàn.", nil
		}
		gen := s.gen
		time.AfterFunc(3*time.Second, func() {
			s.Lock()
			defer s.Unlock()
			if s.Test || s.Paused || s.gen != gen {
				s.log("Đã hủy thử do thay đổi ngữ cảnh")
				return
			}
			s.push([]engine.Action{{Steps: a}})
		})
		return "Thực thi sau 3 giây nếu vẫn giữ nguyên cửa sổ và tab.", nil
	case "/pause":
		s.Paused = !s.Paused
		s.cancel()
	case "/mode":
		if runtime.GOOS != "windows" {
			return nil, errors.New("Môi trường kiểm tra chỉ cho phép Test Mode")
		}
		if e := p.Write(filepath.Join(s.dir, "mode"), []byte(strconv.FormatBool(!s.Test))); e != nil {
			return nil, e
		}
		s.Test = !s.Test
		s.cancel()
	case "/startup":
		if e := oswin.SetStartup(!s.Startup); e != nil {
			return nil, e
		}
		s.Startup = oswin.Startup()
	case "/reconnect":
		s.reconnect()
	default:
		return nil, bad
	}
	return true, nil
}
func main() {
	dir, e := os.UserConfigDir()
	if e != nil {
		return
	}
	if runtime.GOOS == "windows" {
		dir = os.Getenv("LOCALAPPDATA")
	}
	dir = filepath.Join(dir, "MacroPadStudio")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	bridge := filepath.Join(dir, "bridge.token")
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "chrome-extension://") {
		if os.Args[1] == api.Extension {
			api.Native(bridge)
		}
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "--install" || os.Args[1] == "--uninstall") {
		if err := setup(dir, os.Args[1]); err != nil {
			oswin.Alert("Đóng Studio, Chrome và Edge rồi thử lại.\n" + err.Error())
			os.Exit(1)
		}
		return
	}
	if !oswin.Single() {
		oswin.Alert("MacroPad Studio đang chạy. Mở từ khay hệ thống.")
		return
	}
	ln, e := net.Listen("tcp4", api.Addr)
	if e != nil {
		oswin.Alert("Không thể mở " + api.Addr)
		return
	}
	s := &studio{dir: dir, queue: make(chan job, 12), reset: make(chan struct{}, 1)}
	s.cfg, e = p.Decode(defaults)
	if e != nil {
		panic(e)
	}
	mode, _ := os.ReadFile(filepath.Join(dir, "mode"))
	s.Test = string(mode) != "false" || runtime.GOOS != "windows"
	if b, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil {
		if c, err := p.Decode(b); err == nil {
			s.cfg = c
		} else {
			s.Test = true
			s.log("JSON lỗi · khôi phục từ config.json.bak trước khi lưu")
		}
	} else if !os.IsNotExist(err) {
		s.Test = true
		s.log("Không đọc được config.json")
	}
	s.Startup = oswin.Startup()
	s.refresh(time.Now())
	s.log("Studio 2.0 · USB CDC")
	files, _ := fs.Sub(assets, "web")
	server := api.API{UI: api.Token(), Bridge: api.Token(), Files: files, Call: s.call}
	if p.Write(bridge, []byte(server.Bridge)) != nil {
		oswin.Alert("Không thể ghi bridge.token")
		return
	}
	defer os.Remove(bridge)
	srv := http.Server{Handler: server, ReadTimeout: 4 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8192}
	go srv.Serve(ln)
	defer srv.Close()
	go s.run()
	go device.Hooks{Port: func() string { s.Lock(); defer s.Unlock(); return s.cfg.Port }, Reset: s.reset, State: s.link, Receive: s.receive}.Run()
	go func() {
		for range time.Tick(30 * time.Millisecond) {
			s.Lock()
			now := time.Now()
			s.refresh(now)
			s.push(s.gesture.Flush(now))
			s.Unlock()
		}
	}()
	open := func(page string) { oswin.Open(api.Origin + "/#" + server.UI + "/" + page) }
	if len(os.Args) < 2 || os.Args[1] != "--background" {
		open("device")
	}
	oswin.Tray(func() []string {
		s.Lock()
		defer s.Unlock()
		auto, pause := "Auto Profile: On", "Pause Macro Pad"
		if s.cfg.Locked != "" {
			auto = "Auto Profile: Off"
		}
		if s.Paused {
			pause = "Resume Macro Pad"
		}
		return []string{"Open MacroPad Studio", "Active Profile: " + s.cfg.Find(s.Active).Name, auto, pause, "Reconnect Device", "Diagnostics", "Exit"}
	}, func(i int) {
		switch i {
		case 1:
			open("device")
		case 3:
			s.Lock()
			if s.toggleAuto() != nil {
				s.log("Không lưu được profile")
			}
			s.Unlock()
		case 4:
			s.call("/pause", nil)
		case 5:
			s.call("/reconnect", nil)
		case 6:
			open("diagnostics")
		}
	})
}
