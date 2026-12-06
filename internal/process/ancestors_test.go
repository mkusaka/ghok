//go:build darwin || linux

package process

import (
	"os"
	"testing"
)

func TestAncestors(t *testing.T) {
	got := Ancestors()
	// The test binary's parent (go test) runs as our user, so name and path are readable.
	if len(got) == 0 || got[0].PID != os.Getppid() || got[0].Name == "" || got[0].Path == "" {
		t.Fatalf("Ancestors() = %+v, want first entry to be parent %d with name and path", got, os.Getppid())
	}
	if len(got) > 32 {
		t.Fatalf("walk exceeded cap: %d entries", len(got))
	}
}
