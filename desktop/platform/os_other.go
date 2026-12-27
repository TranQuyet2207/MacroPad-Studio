//go:build !windows

package platform

import (
	"errors"
	"fmt"
	cx "studio/desktop/context"
	"studio/desktop/profiles"
)

func Single() bool                             { return true }
func Foreground() cx.Window                    { return cx.Window{} }
func Alert(s string)                           { fmt.Println(s) }
func Open(s string) error                      { fmt.Println(s); return nil }
func Startup() bool                            { return false }
func SetStartup(bool) error                    { return errors.New("Windows required") }
func System(cx.Window, func() bool) error      { return errors.New("disabled") }
func Execute(profiles.Step, func() bool) error { return errors.New("disabled") }
func Tray(func() []string, func(int))          { select {} }
