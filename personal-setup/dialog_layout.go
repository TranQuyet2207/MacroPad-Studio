package main

import "encoding/binary"

// TASKDIALOGCONFIG and TASKDIALOG_BUTTON are byte-packed by commctrl.h.
// These serializers deliberately target the Win64 layout.
type packed struct{ b []byte }

func (p *packed) u32(x uint32) { p.b = binary.LittleEndian.AppendUint32(p.b, x) }
func (p *packed) u64(x uint64) { p.b = binary.LittleEndian.AppendUint64(p.b, x) }
func buttonBytes(id uint32, label uint64) []byte {
	p := packed{}
	p.u32(id)
	p.u64(label)
	return p.b
}
func dialogBytes(title, instr, content, buttons, footer uint64, n uint32) []byte {
	p := packed{}
	p.u32(160)
	p.u64(0)    // parent
	p.u64(0)    // module
	p.u32(0x18) // allow cancellation + command links
	p.u32(0x20) // Close common button
	p.u64(title)
	p.u64(0) // icon
	p.u64(instr)
	p.u64(content)
	p.u32(n)
	p.u64(buttons)
	p.u32(8) // IDCLOSE as a safe default
	p.u32(0)
	p.u64(0)
	p.u32(0)
	for i := 0; i < 5; i++ {
		p.u64(0)
	}
	p.u64(footer)
	p.u64(0)
	p.u64(0)
	p.u32(0)
	return p.b
}
