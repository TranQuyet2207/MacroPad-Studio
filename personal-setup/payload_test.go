package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPayload(t *testing.T) {
	b, e := studioBytes()
	if e != nil || len(b) < 2 || !bytes.Equal(b[:2], []byte("MZ")) {
		t.Fatal("payload", e)
	}
	original, e := os.ReadFile("../bin/MacroPadStudio.exe")
	if e != nil || !bytes.Equal(original, b) {
		t.Fatal("installer must contain exact V2 executable", e)
	}
}
func TestFirmwareExport(t *testing.T) {
	root := t.TempDir()
	a, e := exportFirmware(root)
	if e != nil {
		t.Fatal(e)
	}
	b, e := exportFirmware(root)
	if e != nil || a == b {
		t.Fatal("overwrite", e)
	}
	for _, p := range []string{a, b} {
		src, e := os.ReadFile(filepath.Join(p, "MacroPad_USB", "MacroPad_USB.ino"))
		if e != nil {
			t.Fatal(e)
		}
		original, e := os.ReadFile("../firmware/MacroPad_USB/MacroPad_USB.ino")
		if e != nil || !bytes.Equal(src, original) {
			t.Fatal("wrong firmware", e)
		}
		help, e := os.ReadFile(filepath.Join(p, "HUONG_DAN_NAP.txt"))
		if e != nil || !strings.Contains(string(help), "2.0.17") {
			t.Fatal("no instructions", e)
		}
	}
}
func TestDialogABI(t *testing.T) {
	a := dialogBytes(1, 2, 3, 4, 5, 4)
	if len(a) != 160 || binary.LittleEndian.Uint32(a) != 160 {
		t.Fatal("config size", len(a))
	}
	for _, p := range []struct {
		o int
		v uint64
	}{{28, 1}, {44, 2}, {52, 3}, {64, 4}, {132, 5}} {
		if got := binary.LittleEndian.Uint64(a[p.o:]); got != p.v {
			t.Fatalf("offset %d got %d want %d", p.o, got, p.v)
		}
	}
	b := buttonBytes(101, 123)
	if len(b) != 12 || binary.LittleEndian.Uint32(b) != 101 || binary.LittleEndian.Uint64(b[4:]) != 123 {
		t.Fatal("button layout")
	}
}
