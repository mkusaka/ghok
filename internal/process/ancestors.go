//go:build darwin || linux

package process

import "os"

// Ancestor is one process above ghok. Name and Path are best effort and
// omitted when the OS refuses them; argv and environment are never read.
type Ancestor struct {
	PID  int    `json:"pid"`
	Name string `json:"name,omitempty"`
	Path string `json:"path,omitempty"`
}

// Ancestors walks from the parent process up to pid 1. It is racy (a parent
// can exit and its pid be reused mid-walk) and unauthenticated metadata.
func Ancestors() []Ancestor {
	var out []Ancestor
	seen := map[int]bool{}
	for pid := os.Getppid(); pid > 0 && !seen[pid] && len(out) < 32; {
		seen[pid] = true
		ppid, name, path, ok := procInfo(pid)
		if !ok {
			break
		}
		out = append(out, Ancestor{PID: pid, Name: name, Path: path})
		if pid == 1 {
			break
		}
		pid = ppid
	}
	return out
}
