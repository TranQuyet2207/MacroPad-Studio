package engine

import (
	"studio/desktop/device"
	"studio/desktop/profiles"
	"time"
)

type Action struct {
	System bool
	Steps  []profiles.Step
}
type state struct {
	down, fired, second bool
	pending             time.Time
	next                uint32
	binding             profiles.Binding
}
type Gestures [6]state

const DoubleWindow = 260 * time.Millisecond

func (g *Gestures) Flush(now time.Time) (out []Action) {
	for i := range g {
		s := &g[i]
		if !s.pending.IsZero() && !now.Before(s.pending) {
			out = append(out, Action{Steps: s.binding.Tap})
			s.pending = time.Time{}
		}
	}
	return
}
func (g *Gestures) Feed(e device.Event, p *profiles.Profile, now time.Time) (out []Action) {
	out = g.Flush(now)
	s := &g[e.Key-1]
	send := func(a []profiles.Step) {
		if len(a) > 0 {
			out = append(out, Action{Steps: a})
		}
	}
	if e.Kind == "DOWN" {
		if s.down {
			return
		}
		*s = state{down: true, second: !s.pending.IsZero()}
		if e.Key == 1 {
			return
		}
		b := p.Keys[e.Key-2]
		s.binding = b
		s.next = uint32(b.HoldMS)
		if len(b.Long)+len(b.Double) == 0 {
			send(b.Tap)
			s.fired = true
		}
		return
	}
	if !s.down {
		return
	}
	if e.Key == 1 {
		if e.Kind == "HOLD" && e.MS >= 2000 && !s.fired {
			out = append(out, Action{System: true})
			s.fired = true
		}
		if e.Kind == "UP" {
			*s = state{}
		}
		return
	}
	b := s.binding
	if !s.fired && len(b.Long) > 0 && e.MS >= uint32(b.HoldMS) {
		send(b.Long)
		s.fired = true
	}
	if e.Kind == "TICK" && b.RepeatMS > 0 && e.MS >= s.next {
		send(b.Tap)
		s.next = e.MS + uint32(b.RepeatMS)
	}
	if e.Kind == "UP" {
		s.down = false
		if !s.fired {
			if s.second {
				send(b.Double)
			} else if len(b.Double) > 0 {
				s.pending = now.Add(DoubleWindow)
			} else {
				send(b.Tap)
			}
		}
	}
	return
}
