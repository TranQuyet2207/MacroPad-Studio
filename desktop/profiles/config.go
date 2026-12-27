package profiles

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Step struct {
	Type  string
	Value string
}
type Binding struct {
	Name, Icon        string
	Tap, Long, Double []Step
	HoldMS, RepeatMS  int
}
type Profile struct {
	ID, Name string
	Rules    []string
	Keys     []Binding
}
type Config struct {
	Version             int
	Profiles            []Profile
	Locked, Port, Theme string
}

var idRE = regexp.MustCompile("^[a-zA-Z0-9_-]{1,48}$")
var exeRE = regexp.MustCompile("(?i)^[a-z0-9 _().+-]+[.]exe$")
var hostRE = regexp.MustCompile("^[a-z0-9]([a-z0-9-]*[a-z0-9])?([.][a-z0-9]([a-z0-9-]*[a-z0-9])?)*$")
var portRE = regexp.MustCompile("^COM[1-9][0-9]{0,3}$")
var pathRE = regexp.MustCompile(`^[a-zA-Z]:\\[^:*?"<>|/\x00-\x1f]+$`)

func Domain(s string) bool { return len(s) <= 253 && hostRE.MatchString(s) }
func Rule(s string) bool {
	t, v, ok := strings.Cut(s, ":")
	if !ok || len(v) > 512 {
		return false
	}
	switch t {
	case "app":
		return exeRE.MatchString(v)
	case "domain":
		return Domain(v)
	case "url":
		u, e := url.Parse(v)
		return e == nil && (u.Scheme == "http" || u.Scheme == "https") && Domain(u.Hostname()) && u.User == nil && !strings.ContainsAny(v, "?# ") && u.Path != ""
	}
	return false
}

var codes = map[string]byte{"Ctrl": 17, "Alt": 18, "Shift": 16, "Win": 91, "Space": 32, "Enter": 13, "Escape": 27, "Backspace": 8, "Tab": 9, "Delete": 46, "Insert": 45, "Home": 36, "End": 35, "PageUp": 33, "PageDown": 34, "Left": 37, "Up": 38, "Right": 39, "Down": 40, "PrintScreen": 44, "/": 191, ".": 190, ",": 188, "-": 189, "=": 187, "\u0060": 192, "[": 219, "]": 221, ";": 186, "'": 222, "\\": 220}

func init() {
	for i := 1; i <= 24; i++ {
		codes[fmt.Sprintf("F%d", i)] = byte(111 + i)
	}
	for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" {
		codes[string(r)] = byte(r)
	}
}
func Chord(s string) []byte {
	parts := strings.Split(s, "+")
	var out []byte
	seen := map[string]bool{}
	for i, k := range parts {
		mod := k == "Ctrl" || k == "Shift" || k == "Alt" || k == "Win"
		if codes[k] == 0 || seen[k] || mod != (i < len(parts)-1) {
			return nil
		}
		seen[k] = true
		out = append(out, codes[k])
	}
	// Do not expose Run or the system security sequence as macro actions.
	if seen["Win"] && seen["R"] || seen["Ctrl"] && seen["Alt"] && seen["Delete"] {
		return nil
	}
	return out
}
func Valid(s Step) bool {
	v := s.Value
	if len(v) > 4096 || strings.ContainsRune(v, 0) {
		return false
	}
	switch s.Type {
	case "key":
		return len(Chord(v)) > 0
	case "text":
		return v != ""
	case "delay":
		return regexp.MustCompile("^(?:[1-9][0-9]{0,3}|10000)$").MatchString(v)
	case "website":
		u, e := url.Parse(v)
		return e == nil && (u.Scheme == "https" || u.Scheme == "http") && Domain(u.Hostname()) && u.User == nil
	case "app", "file", "folder":
		if !pathRE.MatchString(v) {
			return false
		}
		if s.Type == "folder" {
			return true
		}
		name := strings.ToLower(v[strings.LastIndex(v, "\\")+1:])
		if s.Type == "app" {
			return exeRE.MatchString(name) && !regexp.MustCompile("^(cmd|powershell|pwsh|mshta|wscript|cscript|rundll32|regsvr32|shutdown|conhost|wt|reg|msiexec)[.]exe$").MatchString(name)
		}
		return regexp.MustCompile("[.](txt|md|pdf|docx|xlsx|pptx|png|jpg|jpeg|bmp|mp3|mp4|stl|step|ino)$").MatchString(name)
	case "mute", "volUp", "volDown", "play", "next", "previous", "screenshot", "lock", "desktop", "taskManager", "explorer":
		return v == ""
	}
	return false
}
func Steps(list []Step) bool {
	if len(list) > 16 {
		return false
	}
	for _, s := range list {
		if !Valid(s) {
			return false
		}
	}
	return true
}
func (c Config) Find(id string) *Profile {
	for i := range c.Profiles {
		if c.Profiles[i].ID == id {
			return &c.Profiles[i]
		}
	}
	return nil
}
func (c Config) Validate() error {
	if c.Version != 2 || len(c.Profiles) > 80 || c.Find("default") == nil || c.Find("browser") == nil || c.Locked != "" && c.Find(c.Locked) == nil || c.Port != "" && !portRE.MatchString(c.Port) || c.Theme != "light" && c.Theme != "dark" {
		return errors.New("Sai phiên bản, profile mặc định, COM hoặc giao diện")
	}
	ids, rules := map[string]bool{}, map[string]bool{}
	for _, p := range c.Profiles {
		if !idRE.MatchString(p.ID) || ids[p.ID] || len(p.Keys) != 5 || strings.TrimSpace(p.Name) == "" || len(p.Name) > 96 || p.Rules == nil || len(p.Rules) > 64 {
			return errors.New("Kiểm tra ID, tên và 5 phím mỗi profile")
		}
		ids[p.ID] = true
		for _, r := range p.Rules {
			if !Rule(r) || rules[r] {
				return fmt.Errorf("Quy tắc trùng hoặc sai: %.100s", r)
			}
			rules[r] = true
		}
		for i, k := range p.Keys {
			if k.Tap == nil || k.Long == nil || k.Double == nil || len(k.Name) > 90 || !idRE.MatchString(k.Icon) || k.HoldMS < 250 || k.HoldMS > 5000 || !Steps(k.Tap) || !Steps(k.Long) || !Steps(k.Double) {
				return fmt.Errorf("%s · SW%d: kiểm tra tên, thời gian, đường dẫn hoặc phím tắt", p.Name, i+2)
			}
			if k.RepeatMS != 0 && (k.RepeatMS < 80 || k.RepeatMS > 2000 || len(k.Tap) != 1 || len(k.Long)+len(k.Double) != 0 || !repeatable(k.Tap[0])) {
				return errors.New("Lặp chỉ dùng với một hành động âm lượng hoặc phím điều hướng, không kèm giữ/nhấn đúp")
			}
		}
	}
	return nil
}
func repeatable(s Step) bool {
	return s.Type == "volUp" || s.Type == "volDown" || s.Type == "key" && regexp.MustCompile("^(Left|Up|Right|Down|PageUp|PageDown)$").MatchString(s.Value)
}
func Decode(data []byte) (Config, error) {
	var c Config
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if len(data) > 512*1024 || d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
		return c, errors.New("JSON sai cấu trúc hoặc vượt 512 KiB")
	}
	return c, c.Validate()
}
func Write(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), "mps-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Rename(f.Name(), path)
	}
	return e
}
