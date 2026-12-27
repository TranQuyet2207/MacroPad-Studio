//go:build !windows

package device

import (
	"errors"
	"io"
)

func ports() []string                         { return nil }
func open(string) (io.ReadWriteCloser, error) { return nil, errors.New("Windows required") }
