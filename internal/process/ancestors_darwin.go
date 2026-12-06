//go:build darwin

package process

import (
	"bytes"
	"unsafe"
)

func procInfo(pid int) (ppid int, name, path string, ok bool) {
	// proc_bsdshortinfo: pid, ppid, pgid, status, 16-byte comm, eight u32s.
	var info [16]uint32
	n, _, _ := darwinLibcCall6(pidinfoAddress(), uintptr(pid), 13 /* PROC_PIDT_SHORTBSDINFO */, 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0)
	if n != unsafe.Sizeof(info) {
		return 0, "", "", false
	}
	comm := unsafe.Slice((*byte)(unsafe.Pointer(&info[4])), 16)
	if i := bytes.IndexByte(comm, 0); i >= 0 {
		comm = comm[:i]
	}
	// PROC_PIDPATHINFO=11 (what proc_pidpath wraps); MAXSIZE is 4*MAXPATHLEN.
	var buf [4096]byte
	_, _, _ = darwinLibcCall6(pidinfoAddress(), uintptr(pid), 11, 0, uintptr(unsafe.Pointer(&buf)), uintptr(len(buf)), 0)
	if i := bytes.IndexByte(buf[:], 0); i > 0 {
		path = string(buf[:i])
	}
	return int(info[1]), string(comm), path, true
}
