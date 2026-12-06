//go:build linux

package process

import (
	"bytes"
	"os"
	"strconv"
)

func procInfo(pid int) (ppid int, name, path string, ok bool) {
	dir := "/proc/" + strconv.Itoa(pid)
	b, err := os.ReadFile(dir + "/stat")
	if err != nil {
		return 0, "", "", false
	}
	// "pid (comm) state ppid ..."; comm itself can contain ')'.
	open, end := bytes.IndexByte(b, '('), bytes.LastIndexByte(b, ')')
	if open < 0 || end < open {
		return 0, "", "", false
	}
	fields := bytes.Fields(b[end+1:])
	if len(fields) < 2 {
		return 0, "", "", false
	}
	if ppid, err = strconv.Atoi(string(fields[1])); err != nil {
		return 0, "", "", false
	}
	path, _ = os.Readlink(dir + "/exe") // EACCES for other users' processes
	return ppid, string(b[open+1 : end]), path, true
}
