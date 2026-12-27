package device

import (
	w "golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"io"
	"regexp"
	"strings"
	"unsafe"
)

func ports() []string {
	guid := w.GUID{Data1: 0x4d36e978, Data2: 0xe325, Data3: 0x11ce, Data4: [8]byte{0xbf, 0xc1, 8, 0, 0x2b, 0xe1, 3, 0x18}}
	set, e := w.SetupDiGetClassDevsEx(&guid, "", 0, w.DIGCF_PRESENT, 0, "")
	if e != nil {
		return nil
	}
	defer set.Close()
	var names []string
	for i := 0; ; i++ {
		d, e := set.EnumDeviceInfo(i)
		if e != nil {
			break
		}
		id, _ := set.DeviceInstanceID(d)
		if !strings.Contains(strings.ToUpper(id), "VID_303A") {
			continue
		}
		h, e := set.OpenDevRegKey(d, w.DICS_FLAG_GLOBAL, 0, w.DIREG_DEV, w.KEY_QUERY_VALUE)
		if e != nil {
			continue
		}
		k := registry.Key(h)
		p, _, e := k.GetStringValue("PortName")
		k.Close()
		if e == nil && regexp.MustCompile("^COM[0-9]+$").MatchString(p) {
			names = append(names, p)
		}
	}
	return names
}

type serial struct{ h w.Handle }

func (s serial) Close() error { return w.CloseHandle(s.h) }
func (s serial) Read(p []byte) (int, error) {
	var n uint32
	e := w.ReadFile(s.h, p, &n, nil)
	return int(n), e
}
func (s serial) Write(p []byte) (int, error) {
	var n uint32
	e := w.WriteFile(s.h, p, &n, nil)
	return int(n), e
}
func open(name string) (io.ReadWriteCloser, error) {
	ptr, _ := w.UTF16PtrFromString(`\\.\` + name)
	h, e := w.CreateFile(ptr, w.GENERIC_READ|w.GENERIC_WRITE, 0, nil, w.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, e
	}
	d := w.DCB{}
	d.DCBlength = uint32(unsafe.Sizeof(d))
	if e = w.GetCommState(h, &d); e == nil {
		d.BaudRate = 115200
		d.Flags = 0x11
		d.ByteSize = 8
		d.Parity = 0
		d.StopBits = 0
		e = w.SetCommState(h, &d)
	}
	if e == nil {
		e = w.SetCommTimeouts(h, &w.CommTimeouts{ReadIntervalTimeout: 3, ReadTotalTimeoutConstant: 30, WriteTotalTimeoutConstant: 350})
	}
	if e == nil {
		e = w.PurgeComm(h, 0x0f)
	}
	if e != nil {
		w.CloseHandle(h)
		return nil, e
	}
	return serial{h}, nil
}
