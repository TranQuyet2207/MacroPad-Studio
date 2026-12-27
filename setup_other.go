//go:build !windows

package main

import "errors"

func setup(string, string) error { return errors.New("Windows only") }
