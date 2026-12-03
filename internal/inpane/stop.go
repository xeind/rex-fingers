package inpane

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ttyName turns /dev/ttys003 into ttys003 and /dev/pts/3 into pts/3, the
// form ps -t expects on both macOS and Linux.
func ttyName(path string) string {
	return strings.TrimPrefix(path, "/dev/")
}

// Lock takes a non-blocking advisory lock for the terminal at path so two
// concurrent show --pid runs cannot overlap and leave the terminal in raw
// mode. Callers must invoke the returned unlock function when done.
func Lock(path string) (func(), error) {
	name := strings.ReplaceAll(ttyName(path), "/", "_")
	lockPath := filepath.Join(os.TempDir(), "rex-fingers-tty-"+name+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("terminal %s is already locked by another run", path)
	}
	unlocked := false
	return func() {
		if unlocked {
			return
		}
		unlocked = true
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// waitStopped polls ps briefly until pid enters (wantStopped=true) or
// leaves (wantStopped=false) the stopped state, so a parent shell does not
// observe its child stopped and reclaim the terminal.
func waitStopped(pid int, wantStopped bool) {
	id := strconv.Itoa(pid)
	deadline := time.Now().Add(50 * time.Millisecond)
	for {
		out, err := exec.Command("ps", "-o", "stat=", "-p", id).Output()
		if err != nil {
			return
		}
		stat := strings.TrimSpace(string(out))
		if stat == "" || strings.HasPrefix(stat, "Z") {
			return
		}
		if strings.HasPrefix(stat, "T") == wantStopped {
			return
		}
		if time.Now().After(deadline) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// stopOrder reads `ps -o pid=,ppid=,stat=` of one terminal and returns the
// processes to stop, each parent before its children. A process already
// stopped is left out, so that waking the others does not wake a job the
// user suspended; so is a zombie.
func stopOrder(ps string) []int {
	parent := map[int]int{}
	var pids []int
	for _, line := range strings.Split(ps, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		parent[pid] = ppid
		if !strings.HasPrefix(f[2], "T") && !strings.HasPrefix(f[2], "Z") {
			pids = append(pids, pid)
		}
	}
	depth := func(pid int) int {
		d := 0
		for seen := map[int]bool{}; !seen[pid]; d++ {
			seen[pid] = true
			up, ok := parent[pid]
			if !ok {
				break
			}
			pid = up
		}
		return d
	}
	sort.SliceStable(pids, func(i, j int) bool { return depth(pids[i]) < depth(pids[j]) })
	return pids
}

// Stop stops every running process on the terminal at path, so that
// another process can read the keys typed into it, and returns the
// function that wakes them. A shell is stopped before its child and woken
// after it: a shell that sees its child stopped takes the terminal back,
// and the child then dies on its next read.
//
// A process that cannot be stopped would still read the keys, so Stop
// wakes the rest and fails. A second process wakes the terminal after
// limit when this one has been killed.
func Stop(path string, limit time.Duration) (wake func(), err error) {
	out, err := exec.Command("ps", "-t", ttyName(path), "-o", "pid=,ppid=,stat=").Output()
	if err != nil {
		return nil, fmt.Errorf("ps -t %s: %w", ttyName(path), err)
	}
	down := stopOrder(string(out))
	if len(down) == 0 {
		return nil, fmt.Errorf("no process on %s", path)
	}
	up := make([]string, len(down))
	for i, pid := range down {
		up[len(down)-1-i] = strconv.Itoa(pid)
	}
	waitSec := max(int(limit.Seconds())+2, 2)
	watchdog := exec.Command("sh", "-c", fmt.Sprintf("sleep %d; for p in %s; do kill -CONT \"$p\" 2>/dev/null; sleep 0.02; done", waitSec, strings.Join(up, " ")))
	watchdog.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := watchdog.Start(); err != nil {
		return nil, err
	}
	woken := false
	wake = func() {
		if woken {
			return
		}
		woken = true
		for i, pid := range up {
			n, _ := strconv.Atoi(pid)
			syscall.Kill(n, syscall.SIGCONT)
			if i+1 < len(up) {
				waitStopped(n, false)
			}
		}
		syscall.Kill(-watchdog.Process.Pid, syscall.SIGKILL)
		watchdog.Wait()
	}
	for i, pid := range down {
		if err := syscall.Kill(pid, syscall.SIGSTOP); err != nil && !errors.Is(err, syscall.ESRCH) {
			wake()
			return nil, fmt.Errorf("cannot stop process %d: %w", pid, err)
		}
		if i+1 < len(down) {
			waitStopped(pid, true)
		}
	}
	return wake, nil
}
