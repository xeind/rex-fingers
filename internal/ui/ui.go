// Package ui draws the captured screen with hints over it in the overlay
// terminal and turns key presses into a selection.
package ui

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"github.com/xeind/rex-fingers/internal/hints"
	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/patterns"
	"github.com/xeind/rex-fingers/internal/screen"
)

// Target is one highlighted match.
type Target struct {
	Hint string
	Text string
	Row  int // 0-based row on the captured screen
	Cell int // first cell of the copied part
	Span int // cells the copied part covers
	// Segments is the copied part row by row; the first is Row, Cell,
	// Span. A match on a line the terminal wrapped has one per row.
	Segments []Segment
}

// Segment is the part of a match on one row.
type Segment struct {
	Row, Cell, Span int
}

// Modifier tells which key family selected the target.
type Modifier int

const (
	Plain Modifier = iota
	Shift
	Ctrl
	Alt
)

// String names the modifier as tmux-fingers does in the MODIFIER
// environment variable.
func (m Modifier) String() string {
	switch m {
	case Shift:
		return "shift"
	case Ctrl:
		return "ctrl"
	case Alt:
		return "alt"
	}
	return "main"
}

// Selection is what the user picked, or Cancelled.
type Selection struct {
	Target    *Target
	Modifier  Modifier
	Cancelled bool
}

// Style holds SGR parameter strings, such as "1;33;7".
type Style struct {
	Hint      string
	Highlight string
}

// Options configure a run.
type Options struct {
	Alphabet string
	Style    Style
	// Align says which edge of the captured screen to keep when the overlay
	// has fewer rows than the pane: "bottom" or "top". "text" keeps the
	// bottom after it has given up the blank rows below the text, as a
	// terminal that shrinks does.
	Align string
	// NoDim keeps the screen at full brightness instead of dimming
	// everything that is not a match.
	NoDim bool
	// HintPosition puts the hint over the start ("left") or the end
	// ("right") of the match, or in the blank cells before it ("gutter",
	// which falls back to "right", or "left" at the right edge).
	HintPosition string
	// Timeout bounds the wait for the overlay to reach its final size.
	Timeout time.Duration
	// Flash is how long a picked match is shown in reverse video before
	// the overlay closes. Zero shows nothing.
	Flash time.Duration
}

// Timing is called with a label at each step toward the first frame. It
// is a no-op unless the caller wants measurements.
var Timing = func(string) {}

// Overlay owns the overlay terminal for one run.
type Overlay struct {
	// InPlace makes Run draw over the screen it runs on and repaint it from
	// the capture after, with no alternate screen: the Rex app for iPhone
	// gives the alternate screen fewer rows, and the screen jumps when the
	// overlay leaves it. CursorHidden and NoWrap are the screen's modes
	// before the run, which the repaint puts back.
	InPlace      bool
	CursorHidden bool
	NoWrap       bool
	// Limit ends a run with no pick after that long. Zero is no limit.
	Limit   time.Duration
	in      *os.File
	out     io.Writer
	scr     screen.Screen
	targets []Target
	opts    Options
	rows    int
	cols    int
	typed   string
}

// New prepares an overlay for a captured screen and its matches.
func New(scr screen.Screen, set *patterns.Set, opts Options) *Overlay {
	if opts.Alphabet == "" {
		opts.Alphabet = hints.DefaultAlphabet
	}
	// The defaults name palette slots, not fixed colors, so they follow the
	// theme: hints are palette 0 on bright blue (12), the rest of a match
	// is bright blue. The screen around them is dimmed, as tmux-fingers does.
	if opts.Style.Hint == "" {
		opts.Style.Hint = "1;38;5;0;48;5;12"
	}
	if opts.Style.Highlight == "" {
		opts.Style.Highlight = "1;38;5;12"
	}
	if opts.Align == "" {
		opts.Align = "bottom"
	}
	if opts.HintPosition == "" {
		opts.HintPosition = "left"
	}
	if opts.Timeout == 0 {
		opts.Timeout = 1500 * time.Millisecond
	}
	o := &Overlay{in: os.Stdin, out: os.Stdout, scr: scr, opts: opts}
	o.findTargets(set)
	return o
}

func (o *Overlay) findTargets(set *patterns.Set) {
	assignHints([]*Overlay{o}, set)
}

// NewSet prepares one overlay per captured screen, with one hint list
// over all of them, so a hint names one match across every pane of a
// window. Each overlay is otherwise the same as New gives.
func NewSet(scrs []screen.Screen, set *patterns.Set, opts Options) []*Overlay {
	ovs := make([]*Overlay, len(scrs))
	for i, scr := range scrs {
		ovs[i] = New(scr, nil, opts)
	}
	assignHints(ovs, set)
	return ovs
}

// assignHints finds the matches on every overlay's screen and gives them
// hints from one list. The same text gets the same hint, so fewer keys
// are needed.
func assignHints(ovs []*Overlay, set *patterns.Set) {
	if set == nil {
		return
	}
	type found struct {
		o *Overlay
		t Target
		w int
	}
	var all []found
	for _, o := range ovs {
		lines := o.scr.Lines
		// Rows the terminal wrapped are matched as one line, so a path
		// or URL that spans rows is one match and copies whole.
		for first := 0; first < len(lines); {
			last := first
			for last+1 < len(lines) && lines[last].Wrap {
				last++
			}
			var joined strings.Builder
			offs := make([]int, 0, last-first+2)
			for r := first; r <= last; r++ {
				offs = append(offs, joined.Len())
				joined.WriteString(lines[r].Text)
			}
			offs = append(offs, joined.Len())
			text := joined.String()
			for _, m := range set.Find(text) {
				var segs []Segment
				for i, r := 0, first; r <= last; i, r = i+1, r+1 {
					lo, hi := max(m.CopyStart, offs[i]), min(m.CopyEnd, offs[i+1])
					if lo >= hi {
						continue
					}
					cell, span := lines[r].CellAt(lo-offs[i], hi-lo)
					if span > 0 {
						segs = append(segs, Segment{Row: r, Cell: cell, Span: span})
					}
				}
				if len(segs) == 0 {
					continue
				}
				all = append(all, found{o, Target{
					Text: text[m.CopyStart:m.CopyEnd],
					Row:  segs[0].Row, Cell: segs[0].Cell, Span: segs[0].Span,
					Segments: segs,
				}, m.Weight})
			}
			first = last + 1
		}
	}
	// The heaviest patterns, the ones picked most, get the first and
	// shortest hints; within a weight, screen order.
	sort.SliceStable(all, func(i, j int) bool { return all[i].w > all[j].w })
	byText := map[string]int{}
	order := []string{}
	for _, f := range all {
		if _, ok := byText[f.t.Text]; !ok {
			byText[f.t.Text] = len(order)
			order = append(order, f.t.Text)
		}
	}
	hs := hints.Generate(ovs[0].opts.Alphabet, len(order))
	for _, f := range all {
		i := byText[f.t.Text]
		if i >= len(hs) {
			continue
		}
		f.t.Hint = hs[i]
		if len(f.t.Hint) > f.t.Span {
			continue
		}
		f.o.targets = append(f.o.targets, f.t)
	}
}

// SetTerminal makes Run read keys from and draw on tty, the terminal of
// another program, in place of this process's own.
func (o *Overlay) SetTerminal(tty *os.File) { o.in, o.out = tty, tty }

// Targets returns the hinted matches.
func (o *Overlay) Targets() []Target { return o.targets }

// Run draws the screen, waits for a hint, and returns the selection. It
// restores the terminal before returning.
func (o *Overlay) Run() (Selection, error) {
	fd := int(o.in.Fd())
	if !term.IsTerminal(fd) {
		return Selection{}, fmt.Errorf("stdin is not a terminal")
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return Selection{}, err
	}
	defer term.Restore(fd, state)
	// A terminal that changed size has moved its rows, and the capture no
	// longer says where they are: then only the modes are put back.
	resized := false
	if o.InPlace {
		fmt.Fprint(o.out, inpane.Begin)
		defer func() {
			scr := o.scr
			if resized {
				scr = screen.Screen{}
			}
			fmt.Fprint(o.out, inpane.Restore(scr, !o.CursorHidden, !o.NoWrap))
		}()
	} else {
		fmt.Fprint(o.out, "\x1b[?1049h\x1b[?25l")
		defer fmt.Fprint(o.out, "\x1b[0m\x1b[?25h\x1b[?1049l")
	}

	// Subscribe before the size wait, so a resize that lands between the
	// wait and the first draw still triggers a redraw.
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	if o.InPlace {
		o.cols, o.rows, _ = term.GetSize(fd)
	} else {
		o.waitForSize(fd)
	}
	Timing(fmt.Sprintf("sized %dx%d", o.cols, o.rows))
	o.draw()
	Timing("drawn")
	stopR, stopW, err := os.Pipe()
	if err != nil {
		return Selection{}, err
	}
	keys := make(chan []byte)
	stopCh := make(chan struct{})
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		defer close(keys)
		defer stopR.Close()
		readLoop(fd, int(stopR.Fd()), stopCh, keys)
	}()
	defer func() {
		close(stopCh)
		stopW.Close()
		<-readerDone
	}()

	var limit <-chan time.Time
	if o.Limit > 0 {
		limit = time.After(o.Limit)
	}
	// SIGWINCH reaches only the terminal's foreground programs, and an
	// overlay on another program's terminal is not one of them.
	var sizeCheck <-chan time.Time
	if o.InPlace {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		sizeCheck = ticker.C
	}
	for {
		select {
		case <-limit:
			return Selection{Cancelled: true}, nil
		case <-sizeCheck:
			if cols, rows, err := term.GetSize(fd); err == nil && (cols != o.cols || rows != o.rows) {
				resized = true
				return Selection{Cancelled: true}, nil
			}
		case <-winch:
			if o.InPlace {
				resized = true
				return Selection{Cancelled: true}, nil
			}
			o.cols, o.rows, _ = term.GetSize(fd)
			o.draw()
		case k, ok := <-keys:
			if !ok {
				return Selection{Cancelled: true}, nil
			}
			before := o.typed
			sel, done := o.handle(k)
			if done {
				// The flash must happen here: the deferred writes above
				// leave the alternate screen as soon as Run returns.
				if sel.Target != nil && o.opts.Flash > 0 {
					o.Flash(o.out, sel.Target)
					time.Sleep(o.opts.Flash)
				}
				return sel, nil
			}
			if o.typed != before {
				o.draw()
			}
		}
	}
}

// waitForSize waits until the overlay is resized from its initial 80 by
// 24, or until the timeout. A new floating pane starts at 80 by 24 and is
// resized by the app a moment later.
func (o *Overlay) waitForSize(fd int) {
	deadline := time.Now().Add(o.opts.Timeout)
	for {
		o.cols, o.rows, _ = term.GetSize(fd)
		if (o.cols != 80 || o.rows != 24) || time.Now().After(deadline) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// readLoop forwards bytes from inFD to keys until stopFD becomes readable
// (its write end closed) or stopCh is closed. Using poll instead of a bare
// blocking Read guarantees the goroutine exits before Run returns, so it
// never steals bytes from a woken pane after show --pid finishes.
func readLoop(inFD, stopFD int, stopCh <-chan struct{}, keys chan<- []byte) {
	buf := make([]byte, 16)
	fds := []unix.PollFd{
		{Fd: int32(inFD), Events: unix.POLLIN},
		{Fd: int32(stopFD), Events: unix.POLLIN},
	}
	for {
		_, err := unix.Poll(fds, -1)
		if err == unix.EINTR {
			continue
		}
		if err != nil || fds[1].Revents != 0 {
			return
		}
		if fds[0].Revents&unix.POLLIN == 0 {
			if fds[0].Revents&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0 {
				return
			}
			continue
		}
		n, err := unix.Read(inFD, buf)
		if err != nil {
			if err == unix.EINTR {
				continue
			}
			return
		}
		if n <= 0 {
			return
		}
		select {
		case keys <- append([]byte(nil), buf[:n]...):
		case <-stopCh:
			return
		}
	}
}
