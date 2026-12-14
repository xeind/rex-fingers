package inpane

import (
	"slices"
	"testing"
)

// A shell must stop before its child and wake after it, whatever order ps
// lists them in. A job the user suspended, and a zombie, are left alone.
func TestStopOrderPutsParentsFirst(t *testing.T) {
	ps := `82702 82601 S+
82601 24406 Ss
82638 82601 T
90001 82702 S+
75910 82601 Z
`
	if got, want := stopOrder(ps), []int{82601, 82702, 90001}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := stopOrder("\n"); len(got) != 0 {
		t.Errorf("no process: got %v", got)
	}
}

func TestTTYNamePreservesSubdir(t *testing.T) {
	if got := ttyName("/dev/ttys003"); got != "ttys003" {
		t.Errorf("mac tty: got %q, want ttys003", got)
	}
	if got := ttyName("/dev/pts/3"); got != "pts/3" {
		t.Errorf("linux tty: got %q, want pts/3", got)
	}
}

func TestLockPreventsConcurrentRunOnSameTTY(t *testing.T) {
	// The lock file stays where Lock made it, so it goes in a folder
	// the test removes, not in the user's TMPDIR.
	t.Setenv("TMPDIR", t.TempDir())
	path := "/dev/ttys-test-lock-" + t.Name()
	unlock, err := Lock(path)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	defer unlock()
	if _, err := Lock(path); err == nil {
		t.Fatal("second concurrent lock succeeded; want error")
	}
	unlock()
	unlock2, err := Lock(path)
	if err != nil {
		t.Fatalf("lock after unlock: %v", err)
	}
	unlock2()
}
