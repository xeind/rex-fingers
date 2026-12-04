package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/rexcli"
	"github.com/xeind/rex-fingers/internal/screen"
	"github.com/xeind/rex-fingers/internal/ui"
)

func show(args []string) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	session := fs.String("session", "", "")
	block := fs.String("block", "", "")
	vtFile := fs.String("vt-file", "", "")
	textFile := fs.String("text-file", "", "")
	rows := fs.Int("rows", 0, "")
	cols := fs.Int("cols", 0, "")
	pid := fs.Int("pid", 0, "")
	cursor := fs.Bool("cursor-visible", true, "")
	wrap := fs.Bool("wraparound", true, "")
	limit := fs.Int("limit", 10, "")
	detach := fs.Bool("detach", false, "")
	opts := addOptions(fs)
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *detach {
		return showDetached(args)
	}
	pane, err := paneTarget(*session, *block)
	if err != nil {
		return err
	}
	*session, *block = pane.Session, pane.Block
	ui.Timing = timing
	timing("start")

	reportReady := readyReporter()
	defer func() { reportReady(fmt.Errorf("stopped before ready")) }()

	var osc io.Writer = os.Stdout
	wake := func() {}
	var tty *os.File
	var stopDeadline time.Time
	if *pid != 0 {
		var release func()
		tty, stopDeadline, release, wake, err = attachTTY(*pid, *limit)
		if err != nil {
			reportReady(err)
			return err
		}
		defer release()
		osc = tty
	}
	reportReady(nil)

	scr, err := loadShowScreen(pane, *vtFile, *textFile, *rows, *cols)
	if err != nil {
		return err
	}
	// The float is two rows shorter than the pane. It keeps the bottom
	// rows, where the prompt is. Typed in a pane, show loses rows to a
	// phone's keyboard, and keeps the text.
	align := "bottom"
	if *vtFile == "" {
		align = "text"
	}
	overlay, err := opts.overlay(scr, align)
	if err != nil {
		return err
	}
	// Only the screen show draws on can be repainted from the capture.
	overlay.InPlace = *vtFile == "" && (tty != nil || pane.Block == os.Getenv("REX_BLOCK"))
	if tty != nil {
		overlay.SetTerminal(tty)
		overlay.CursorHidden, overlay.NoWrap = !*cursor, !*wrap
		overlay.Limit = max(time.Until(stopDeadline), 100*time.Millisecond)
	}

	timing("parsed")
	sel, err := overlay.Run()
	// The pane gets focus back whatever happened; the floating pane closes
	// when this program exits. Rex keeps a pane open when its program exits
	// within a moment of starting, so a very fast hint press waits it out.
	// Typed in a pane, show took no focus and closes no pane.
	if *vtFile != "" {
		defer pane.Focus()
		if lived := time.Since(started); lived < 400*time.Millisecond {
			time.Sleep(400*time.Millisecond - lived)
		}
	}
	wake()
	if err != nil {
		return err
	}
	if sel.Cancelled || sel.Target == nil {
		return nil
	}

	// The float is a pane of its own, and Rex set its REX_BLOCK to the
	// float; the action gets the pane under it.
	setRexTarget(*session, *block)
	return runAction(opts.action(sel.Modifier), sel, *opts.copyCmd, osc, pane.Write, pane.Pwd)
}

// readyReporter returns a one-shot callback that writes "ok" or err to
// REX_FINGERS_READY_FD (used by showDetached) and closes the fd.
func readyReporter() func(error) {
	var readyFile *os.File
	if v := os.Getenv("REX_FINGERS_READY_FD"); v != "" {
		if fd, err := strconv.Atoi(v); err == nil {
			readyFile = os.NewFile(uintptr(fd), "ready")
		}
		os.Unsetenv("REX_FINGERS_READY_FD")
	}
	return func(err error) {
		if readyFile == nil {
			return
		}
		if err != nil {
			fmt.Fprintln(readyFile, err.Error())
		} else {
			fmt.Fprintln(readyFile, "ok")
		}
		readyFile.Close()
		readyFile = nil
	}
}

// attachTTY locks the terminal of pid, opens it read-write, and stops its
// programs for limit seconds so show --pid can read keys from outside the
// pane. release wakes the programs, closes tty, and releases the lock.
func attachTTY(pid, limit int) (tty *os.File, deadline time.Time, release func(), wake func(), err error) {
	if limit <= 0 {
		return nil, time.Time{}, nil, nil, fmt.Errorf("--limit must be positive with --pid")
	}
	path, err := inpane.TTY(pid)
	if err != nil {
		return nil, time.Time{}, nil, nil, err
	}
	unlock, err := inpane.Lock(path)
	if err != nil {
		return nil, time.Time{}, nil, nil, err
	}
	tty, err = os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		unlock()
		return nil, time.Time{}, nil, nil, err
	}
	deadline = time.Now().Add(time.Duration(limit) * time.Second)
	wake, err = inpane.Stop(path, time.Duration(limit)*time.Second)
	if err != nil {
		tty.Close()
		unlock()
		return nil, time.Time{}, nil, nil, err
	}
	release = func() {
		wake()
		tty.Close()
		unlock()
	}
	return tty, deadline, release, wake, nil
}

// loadShowScreen reads the VT and unwrapped text from pre-captured files or
// directly from pane, parses the screen, and joins wrapped rows.
func loadShowScreen(pane rexcli.Pane, vtFile, textFile string, rows, cols int) (screen.Screen, error) {
	var vt string
	size := rexcli.Size{Rows: rows}
	if vtFile != "" {
		data, err := os.ReadFile(vtFile)
		os.Remove(vtFile)
		if err != nil {
			return screen.Screen{}, err
		}
		vt = string(data)
	} else {
		var err error
		if size, err = pane.Size(); err != nil {
			return screen.Screen{}, err
		}
		if vt, err = pane.Capture(); err != nil {
			return screen.Screen{}, err
		}
	}
	scr := screen.Parse(vt, size.Rows)
	var text string
	if textFile != "" {
		data, err := os.ReadFile(textFile)
		os.Remove(textFile)
		if err == nil {
			text = string(data)
		}
	} else if vtFile == "" {
		text, _ = pane.CaptureUnwrapped()
	}
	if text != "" {
		width := cols
		if width == 0 {
			width = size.Columns
		}
		scr.Join(width, text)
	}
	return scr, nil
}

// stripDetachArgs returns the argv for the detached child of show, without
// any form of the --detach flag.
func stripDetachArgs(args []string) []string {
	rest := []string{"show"}
	for _, a := range args {
		if a == "--detach" || a == "-detach" || strings.HasPrefix(a, "--detach=") || strings.HasPrefix(a, "-detach=") {
			continue
		}
		rest = append(rest, a)
	}
	return rest
}

// showDetached starts show again without --detach, in a session of its
// own, waits until the child has stopped the pane's programs (or failed),
// and returns: an action that waited for the pick would hold up every key
// function for as long.
func showDetached(args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	cmd := exec.Command(self, stripDetachArgs(args)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.ExtraFiles = []*os.File{w}
	cmd.Env = append(os.Environ(), "REX_FINGERS_READY_FD=3")
	if err := cmd.Start(); err != nil {
		w.Close()
		return err
	}
	w.Close()
	data, _ := io.ReadAll(r)
	status := strings.TrimSpace(string(data))
	if status != "ok" {
		cmd.Wait()
		if status == "" {
			return fmt.Errorf("detached show exited before starting")
		}
		return fmt.Errorf("%s", status)
	}
	cmd.Process.Release()
	fmt.Println(`{"started":true}`)
	return nil
}

// paneTarget is the pane show hints. Run by hand in a pane, show takes the
// pane from REX_BLOCK, which Rex sets there; a block ID also names its
// session.
func paneTarget(session, block string) (rexcli.Pane, error) {
	if block == "" {
		block = os.Getenv("REX_BLOCK")
	}
	if session == "" {
		session = os.Getenv("REX_SESSION")
	}
	if session == "" {
		session = block
	}
	if block == "" {
		return rexcli.Pane{}, fmt.Errorf("--block is required outside a Rex pane, where REX_BLOCK is not set")
	}
	return rexcli.Pane{Session: session, Block: block}, nil
}

// setRexTarget names the session and pane of the run in REX_SESSION and
// REX_BLOCK for the action, as a terminal in Rex has them, so `rex run`
// in an action opens beside that pane. The Rex server that runs the
// program sets neither. An empty session leaves both as they are.
func setRexTarget(session, block string) {
	if session == "" {
		return
	}
	os.Setenv("REX_SESSION", session)
	os.Setenv("REX_BLOCK", block)
}
