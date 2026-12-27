package device

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	Key  int
	Kind string
	MS   uint32
}
type Session struct {
	Token string
	Seq   uint32
	Ready bool
	Last  time.Time
	down  [6]bool
}

var ErrSync = errors.New("mất đồng bộ USB")

func (s *Session) Parse(line string, now time.Time) (Event, error) {
	var z Event
	f := strings.Fields(line)
	if len(f) == 5 && f[0] == "MPS2" && f[1] == "READY" && f[2] == s.Token && f[3] == "2.0" {
		n, e := strconv.ParseUint(f[4], 10, 32)
		if e != nil || uint32(n) != s.Seq {
			return z, ErrSync
		}
		s.Last = now
		s.Ready = true
		return z, nil
	}
	if len(f) < 2 || !s.Ready || f[0] != "KEY" || f[1] != s.Token {
		return z, nil
	}
	if len(f) != 6 || now.Sub(s.Last) > 3500*time.Millisecond {
		return z, ErrSync
	}
	n, a := strconv.ParseUint(f[2], 10, 32)
	k, b := strconv.Atoi(f[3])
	ms, c := strconv.ParseUint(f[5], 10, 32)
	if a != nil || b != nil || c != nil || k < 1 || k > 6 || uint32(n) != s.Seq+1 {
		return z, ErrSync
	}
	d := &s.down[k-1]
	switch f[4] {
	case "DOWN":
		if *d || ms != 0 {
			return z, ErrSync
		}
		*d = true
	case "UP":
		if !*d {
			return z, ErrSync
		}
		*d = false
	case "TICK":
		if !*d || k == 1 {
			return z, ErrSync
		}
	case "HOLD":
		if !*d || k != 1 || ms < 2000 {
			return z, ErrSync
		}
	default:
		return z, ErrSync
	}
	s.Seq++
	return Event{k, f[4], uint32(ms)}, nil
}

type Hooks struct {
	Port    func() string
	Reset   chan struct{}
	State   func(port, reason string)
	Receive func(Event)
}

func (h Hooks) Run() {
	for {
		names := ports()
		if p := h.Port(); p != "" {
			names = []string{p}
		}
		for _, p := range names {
			err := h.connect(p)
			if err == nil {
				h.State("", "đang kết nối lại")
				break
			}
			h.State("", fmt.Sprintf("%s · %v", p, err))
		}
		select {
		case <-h.Reset:
		case <-time.After(1500 * time.Millisecond):
		}
	}
}
func (h Hooks) connect(name string) error {
	port, e := open(name)
	if e != nil {
		return e
	}
	defer port.Close()
	var b [16]byte
	rand.Read(b[:])
	s := Session{Token: hex.EncodeToString(b[:]), Last: time.Now()}
	buf := make([]byte, 256)
	line := []byte{}
	var next time.Time
	for {
		select {
		case <-h.Reset:
			return nil
		default:
		}
		now := time.Now()
		if now.Sub(s.Last) > 3500*time.Millisecond {
			return errors.New("heartbeat timeout")
		}
		if now.After(next) {
			msg := "HELLO " + s.Token + "\n"
			n, err := io.WriteString(port, msg)
			if err != nil {
				return err
			}
			if n != len(msg) {
				return io.ErrShortWrite
			}
			next = now.Add(time.Second)
		}
		n, err := port.Read(buf)
		if err != nil {
			return err
		}
		now = time.Now()
		if now.Sub(s.Last) > 3500*time.Millisecond {
			return ErrSync
		}
		for _, v := range buf[:n] {
			if v != '\n' {
				if len(line) > 192 {
					return ErrSync
				}
				line = append(line, v)
				continue
			}
			was := s.Ready
			ev, e := s.Parse(string(line), now)
			line = line[:0]
			if e != nil {
				return e
			}
			if !was && s.Ready {
				h.State(name, "MPS2 · 115200")
			}
			if ev.Key != 0 {
				h.Receive(ev)
			}
		}
	}
}
