//go:build windows && amd64

package platform

import (
	"testing"
	"unsafe"
)

func TestLayout(t *testing.T) {
	if unsafe.Sizeof(input{}) != 40 || unsafe.Sizeof(notifyData{}) != 976 || unsafe.Sizeof(message{}) != 48 || unsafe.Sizeof(windowClass{}) != 80 {
		t.Fatal("bad Win64 ABI layout")
	}
}
