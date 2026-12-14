// Package cli is the rex-fingers program: its subcommands, their flags, and
// what a pick does. The main package at the module root only calls Main,
// so that go install of the module path builds the program while the code
// stays out of the root.
//
// rex-fingers shows letter hints over the paths, URLs, hashes, and other
// strings on a Rex pane, and copies the one you pick, like tmux-fingers.
//
// The Lua plugin runs it in one of two ways. With overlay = "pane", draw,
// press, and restore write the hints into the pane's own tty. With
// overlay = "float", show runs in a floating pane that the plugin opens
// over the target pane. Typed in a pane, show hints that pane and reads
// the keys itself, for an app that sends keys past the bindings. Usage:
//
//	rex-fingers show [--session SESSION --block BLOCK] [flags]
//	rex-fingers draw|press|restore --vt-file FILE --rows N --tty PATH|--pid N [flags]
//	rex-fingers patterns
//	rex-fingers layouts
package cli

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/xeind/rex-fingers/internal/hints"
	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/patterns"
	"github.com/xeind/rex-fingers/internal/screen"
	"github.com/xeind/rex-fingers/internal/ui"
)

// version returns the version Go stamped into the binary: the git tag for
// a build from a tagged commit or go install module@tag, a pseudo-version
// for any other commit, and "(devel)" for a build outside a repository.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(devel)"
	}
	return info.Main.Version
}

// protocol numbers the flags and replies the Lua plugin relies on. The
// plugin carries the number it needs and warns when the binary prints a
// lower one, or none: a binary older than the plugin rejects new flags.
// Raise it with every flag or reply field the plugin starts to use.
//
//	1  everything up to v0.4.2, which has no protocol command
//	2  the protocol command
//	3  --remote-paths, and remote_path in press's reply
//	4  --remote, the writer fields in draw's reply, and the reader
//	   command
//	5  --agent-file, and the agent command
//	6  the view command, and view in the agent's arguments
//	7  the mode command, and keys in the agent's arguments
//	8  the matches and copy commands, and --pid and --detach of show
//	9  --modifier, --cwd, --remote-paths, and the JSON reply of copy
//	10 --disabled-patterns, and --session and --block of copy
const protocol = 10

// The special action values, as in tmux-fingers, and :reveal:, which is
// not in tmux-fingers.
const (
	actionCopy   = ":copy:"
	actionPaste  = ":paste:"
	actionOpen   = ":open:"
	actionReveal = ":reveal:"
)

// Main runs the subcommand named by os.Args and exits the process with 1
// on an error and 2 on a usage error.
func Main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "show":
		if err := show(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "rex-fingers:", err)
			os.Exit(1)
		}
	case "draw", "press", "restore":
		if err := paneCommand(os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "rex-fingers:", err)
			os.Exit(1)
		}
	case "matches":
		if err := matches(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "rex-fingers:", err)
			os.Exit(1)
		}
	case "copy":
		if err := copyMatch(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "rex-fingers:", err)
			os.Exit(1)
		}
	case "patterns":
		for _, n := range patterns.Names() {
			fmt.Printf("%-18s %s\n", n, patterns.Builtin[n])
		}
	case "layouts":
		names := make([]string, 0, len(hints.Layouts))
		for n := range hints.Layouts {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			a, _ := hints.Alphabet(n)
			fmt.Printf("%-20s %s\n", n, a)
		}
	case "version":
		fmt.Println(version())
	case "protocol":
		fmt.Println(protocol)
	case "reader":
		// The key reader for a pane on a Rex host, which the plugin starts
		// on the host. The argv comes from here so the plugin holds no
		// shell line.
		fs := flag.NewFlagSet("reader", flag.ExitOnError)
		lifetime := fs.Int("lifetime", 20, "")
		fs.Usage = usage
		fs.Parse(os.Args[2:])
		err := reply(map[string]any{"command": inpane.ReaderCommand(*lifetime), "mark": inpane.ReaderMark,
			"substitute": inpane.SubstituteCommand(*lifetime), "dummy": inpane.DummyCommand()})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "mode":
		if err := modeCommand(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "view":
		if err := viewCommand(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "agent":
		// The agent of a run on a Rex host, which the plugin starts on the
		// host with the host's own rex. Its argv and its marks come from
		// here, as the reader's do.
		fs := flag.NewFlagSet("agent", flag.ExitOnError)
		lifetime := fs.Int("lifetime", 25, "")
		fs.Usage = usage
		fs.Parse(os.Args[2:])
		err := reply(map[string]any{"command": inpane.AgentCommand(*lifetime), "gathered": inpane.AgentGathered,
			"result": inpane.AgentResult, "failed": inpane.AgentFailed})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: rex-fingers show [--session ID --block ID] [flags]
       rex-fingers draw|press|restore --vt-file FILE --rows N --tty PATH|--pid N [flags]
       rex-fingers matches --vt-file FILE --rows N [flags]
       rex-fingers copy --text TEXT [--pid N] [--copy-command CMD]
       rex-fingers patterns
       rex-fingers layouts
       rex-fingers version
       rex-fingers protocol
       rex-fingers reader [--lifetime SECONDS]
       rex-fingers agent [--lifetime SECONDS]
       rex-fingers view --client ID --out FILE [--wait MILLISECONDS]
       rex-fingers mode --client ID --on --name NAME [--limit SECONDS]
       rex-fingers mode --client ID --off [--token FILE]

flags of show:
  --vt-file FILE          the pane's VT capture; read and deleted
  --pid N                 draw on the terminal of process N and read its
                          keys there, with the pane's programs stopped
                          for the run; --limit SECONDS ends it, default 10
  --rows N                the pane's row count, with --vt-file
  --patterns a,b          built-in pattern names; empty means all but digit
  --disabled-patterns a,b built-in pattern names to leave out
  --extra RE              an extra pattern; repeatable
  --main-action ACTION    on a hint; default :copy:
  --shift-action ACTION   on Shift+hint; default :paste:
  --ctrl-action ACTION    on Ctrl+hint; default :open:
  --alt-action ACTION     on Alt+hint; default none
  --copy-command CMD      what :copy: runs; default pbcopy, wl-copy, xclip, or xsel
  --keyboard-layout NAME  qwerty, colemak, dvorak, ...; see layouts
  --alphabet LETTERS      hint letters, overrides the layout
  --hint-position left|right|gutter
  --hint-style STYLE      fg=black,bg=brightblue,bold or SGR; default 1;38;5;0;48;5;12
  --highlight-style STYLE fg=brightblue,bold or SGR; default 1;38;5;12
  --no-dim                keep non-matches at full brightness
  --flash MS              show the picked match in reverse video for MS ms

flags of draw, press, and restore, which draw in the pane's own tty and
also take the flags of show that pick and style the hints:
  --tty PATH              the pane's tty; or --pid N of a process on it
  --remote                the pane is on another machine: --tty names a
                          local file each write is appended to, for the
                          caller to send on; draw's reply holds the argv
                          of a writer to run on that machine
  --agent-file FILE       (draw) with remote panes: write nothing to their
                          files, and write to FILE, as JSON, each pane's
                          frame and restore, the hints, and the actions,
                          for the agent on that machine
  --remote-paths          (press) the pane's paths are on another machine,
                          as in ssh: :open: and :reveal: copy a path and
                          open nothing; --remote implies it
  --cols N                the pane's column count
  --typed LETTERS         hint letters typed so far
  --begin                 (draw) save the cursor before the first draw, and
                          pick up a run left on the pane without restore
  --recover               (restore) repaint only if the pane still shows a
                          run left without restore
  --current-file FILE     (press, restore) the pane's VT captured now; if
                          it differs from what was drawn, the pane wrote
                          output during the run, so only rows that still
                          show the hints are repainted and press does not
                          repaint the frame
  --view-file FILE        (draw) the text of the rows the pane shows; when
                          they are a page of the scrollback, that page is
                          hinted, on the alternate screen
  --await-views           (draw) wait in the background for the app to copy
                          each pane's rows to the clipboard, in the order
                          of the panes, and use them as the view files
  --key a --modifier M    (press) the key; M is main, shift, ctrl, or alt
  --cwd DIR               (press) where an action command runs
  --session ID --block ID (press) the run's session and pane, given to an
                          action command as REX_SESSION and REX_BLOCK
  --cursor-visible=B --wraparound=B  the pane's modes before draw --begin

An ACTION is :copy:, :paste:, :open:, :reveal:, or a shell command that
reads the match on stdin with MODIFIER, HINT, REX_SESSION, and REX_BLOCK
in its environment. Every
pick is copied to the clipboard first, as in tmux-fingers. :open: opens a
URL, a folder, or a file with its default app; :reveal: shows a file in
its folder instead, and a missing path's nearest folder. A relative path
is taken from --cwd.`)
}

// options are the flags that show and the in-pane subcommands share: what
// to match, how hints look, and what a hint does.
type options struct {
	names          *string
	disabled       *string
	extra          multiFlag
	mainAction     *string
	shiftAction    *string
	ctrlAction     *string
	altAction      *string
	copyCmd        *string
	layout         *string
	alphabet       *string
	hintPosition   *string
	hintStyle      *string
	highlightStyle *string
	noDim          *bool
	flash          *int
}

func addOptions(fs *flag.FlagSet) *options {
	o := &options{
		names:          fs.String("patterns", "", ""),
		disabled:       fs.String("disabled-patterns", "", ""),
		mainAction:     fs.String("main-action", actionCopy, ""),
		shiftAction:    fs.String("shift-action", actionPaste, ""),
		ctrlAction:     fs.String("ctrl-action", actionOpen, ""),
		altAction:      fs.String("alt-action", "", ""),
		copyCmd:        fs.String("copy-command", "", ""),
		layout:         fs.String("keyboard-layout", "", ""),
		alphabet:       fs.String("alphabet", "", ""),
		hintPosition:   fs.String("hint-position", "left", ""),
		hintStyle:      fs.String("hint-style", "", ""),
		highlightStyle: fs.String("highlight-style", "", ""),
		noDim:          fs.Bool("no-dim", false, ""),
		flash:          fs.Int("flash", 0, ""),
	}
	fs.Var(&o.extra, "extra", "")
	return o
}

// overlay checks the options, compiles the patterns, and finds the hinted
// matches on scr.
func (o *options) overlay(scr screen.Screen, align string) (*ui.Overlay, error) {
	ovs, err := o.overlays([]screen.Screen{scr}, align)
	if err != nil {
		return nil, err
	}
	return ovs[0], nil
}

// overlays does the same for several screens that share one hint list,
// one per pane of a window.
func (o *options) overlays(scrs []screen.Screen, align string) ([]*ui.Overlay, error) {
	if *o.hintPosition != "left" && *o.hintPosition != "right" && *o.hintPosition != "gutter" {
		return nil, fmt.Errorf("--hint-position must be left, right, or gutter")
	}
	letters := *o.alphabet
	if letters == "" && *o.layout != "" {
		a, ok := hints.Alphabet(*o.layout)
		if !ok {
			return nil, fmt.Errorf("unknown keyboard layout %q; see rex-fingers layouts", *o.layout)
		}
		letters = a
	}
	var selected []string
	if *o.names != "" {
		selected = strings.Split(*o.names, ",")
	}
	if *o.disabled != "" {
		if selected == nil {
			selected = patterns.Default()
		}
		var err error
		if selected, err = patterns.Without(selected, strings.Split(*o.disabled, ",")); err != nil {
			return nil, err
		}
		if len(selected) == 0 {
			return nil, fmt.Errorf("disabled_patterns leaves no pattern on")
		}
	}
	set, err := patterns.Compile(selected, o.extra)
	if err != nil {
		return nil, err
	}
	hint, err := parseStyle(*o.hintStyle)
	if err != nil {
		return nil, fmt.Errorf("hint_style: %v", err)
	}
	highlight, err := parseStyle(*o.highlightStyle)
	if err != nil {
		return nil, fmt.Errorf("highlight_style: %v", err)
	}
	return ui.NewSet(scrs, set, ui.Options{
		Alphabet:     letters,
		Align:        align,
		Style:        ui.Style{Hint: hint, Highlight: highlight},
		NoDim:        *o.noDim,
		HintPosition: *o.hintPosition,
		Timeout:      1500 * time.Millisecond,
		Flash:        time.Duration(*o.flash) * time.Millisecond,
	}), nil
}

// action returns the action configured for a modifier.
func (o *options) action(m ui.Modifier) string {
	switch m {
	case ui.Shift:
		return *o.shiftAction
	case ui.Ctrl:
		return *o.ctrlAction
	case ui.Alt:
		return *o.altAction
	}
	return *o.mainAction
}

var started = time.Now()

// timing appends a timestamp to the file named by REX_FINGERS_TIMING, for
// measuring the time to the first frame.
func timing(label string) {
	path := os.Getenv("REX_FINGERS_TIMING")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	fmt.Fprintf(f, "%s +%dms at %d\n", label, time.Since(started).Milliseconds(), time.Now().UnixMilli())
	f.Close()
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }
