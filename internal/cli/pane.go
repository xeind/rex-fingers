package cli

// The in-pane subcommands draw the hints into the target pane's own tty.
// The Lua plugin runs them through rex.exec and keeps the state between
// key presses: the VT file, the tty, and the letters typed so far. Each
// prints one JSON object on standard output.
//
//	draw     saves the cursor and draws the hints; prints the tty and the
//	         number of hints
//	press    applies one key; repaints, or restores the pane and runs the
//	         action
//	restore  repaints the pane as it was and deletes the VT file
//
// A run covers one pane, given by --pid or --tty with --vt-file, --rows,
// and --cols, or every pane of a window, given by one --pane spec each.
// The panes share one hint list. The first pane is the one the key was
// pressed in: a paste goes there and a shell action runs in its --cwd.
//
// A run can end without restore: a config reload or an app restart drops
// the Lua record of the run, and the hints stay painted. So draw records each pane's
// run in a file named after its tty, with the text it painted. The next
// draw --begin, or restore --recover, reads it: when the pane still shows
// that text, the saved capture is the pane as it was and replaces the new
// one; otherwise the run is dropped.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/screen"
	"github.com/xeind/rex-fingers/internal/ui"
)

// paneSpec is one pane of a run: how to reach its tty, its capture, its
// size, and the terminal modes to put back.
type paneSpec struct {
	tty string
	pid int
	// remote marks a pane on another machine, such as a Rex host. Its tty
	// is out of reach, so tty names a local file instead: every write is
	// appended to it, and the caller sends the bytes to the pane.
	remote bool
	// remotePaths marks a pane whose paths are on another machine, such as
	// one running ssh, though its tty is here. A remote pane's are too.
	remotePaths bool
	vtFile      string
	// textFile is the same screen as unwrapped text; it says which rows
	// the terminal wrapped. Optional.
	textFile string
	rows     int
	cols     int
	cursor   bool
	wrap     bool
	scr      screen.Screen
	// recovered is set when the pane still showed a leftover run's hints
	// and that run's capture now stands in for the new one.
	recovered bool
	// currentFile is the pane's VT as the caller captured it just now,
	// for press and restore. Optional. When it differs from the painted
	// frame the pane wrote output during the run: moved is set and
	// softRows maps each screen row that still shows the frame to the
	// snapshot row to repaint it from. overRows holds, for each row the
	// program wrote into, the VT that puts the captured cells back over
	// the columns that still show the paint.
	currentFile string
	moved       bool
	softRows    map[int]int
	overRows    map[int]string
	// viewFile is the text of the rows the pane shows, which may be a page
	// of its scrollback. Optional; draw --begin finds the rows in the
	// capture and deletes the file.
	viewFile string
	// offset is how many rows above the last row the hinted page ends; 0
	// is the live screen. No tty write reaches the scrollback, so a page
	// above the live screen is painted on the alternate screen: alt.
	offset int
	alt    bool
	// leaveAlt is set when a recovered run was on the alternate screen,
	// which the next draw leaves before it begins.
	leaveAlt bool
	// data is the capture and unwrapped the text file, as read by load.
	data      string
	unwrapped string
}

// parsePaneSpec reads a --pane value: comma-separated key=value pairs
// with the keys tty, pid, vt, text, current, view, rows, cols, cursor,
// wrap, remote, and remote_paths. Temp file names from os.tmpname hold no
// commas.
func parsePaneSpec(s string) (paneSpec, error) {
	p := paneSpec{cursor: true, wrap: true}
	for _, kv := range strings.Split(s, ",") {
		key, value, ok := strings.Cut(kv, "=")
		if !ok {
			return p, fmt.Errorf("--pane: %q is not key=value", kv)
		}
		var err error
		switch key {
		case "tty":
			p.tty = value
		case "pid":
			p.pid, err = strconv.Atoi(value)
		case "vt":
			p.vtFile = value
		case "text":
			p.textFile = value
		case "current":
			p.currentFile = value
		case "view":
			p.viewFile = value
		case "rows":
			p.rows, err = strconv.Atoi(value)
		case "cols":
			p.cols, err = strconv.Atoi(value)
		case "cursor":
			p.cursor, err = strconv.ParseBool(value)
		case "wrap":
			p.wrap, err = strconv.ParseBool(value)
		case "remote":
			p.remote, err = strconv.ParseBool(value)
		case "remote_paths":
			p.remotePaths, err = strconv.ParseBool(value)
		default:
			return p, fmt.Errorf("--pane: unknown key %q", key)
		}
		if err != nil {
			return p, fmt.Errorf("--pane: %s: %v", key, err)
		}
	}
	return p, nil
}

// load resolves the tty and parses the capture.
func (p *paneSpec) load() error {
	if err := p.resolve(); err != nil {
		return err
	}
	data, err := os.ReadFile(p.vtFile)
	if err != nil {
		return err
	}
	p.data, p.unwrapped = string(data), ""
	if p.textFile != "" {
		if text, err := os.ReadFile(p.textFile); err == nil {
			p.unwrapped = string(text)
		}
	}
	p.setPage()
	return nil
}

// setPage parses the page of the capture that ends offset rows above its
// last row, and marks the rows the terminal wrapped.
func (p *paneSpec) setPage() {
	p.scr = screen.ParseAt(p.data, p.rows, p.offset)
	if p.unwrapped != "" {
		p.scr.Join(p.cols, p.unwrapped)
	}
}

// resolve checks the spec and finds the tty of a pane given by pid.
func (p *paneSpec) resolve() error {
	if p.vtFile == "" || p.rows <= 0 {
		return fmt.Errorf("a pane needs vt and rows")
	}
	if p.tty == "" {
		// A remote pane's pid is a process on another machine; looking it
		// up here would find nothing, or an unrelated local terminal.
		if p.remote {
			return fmt.Errorf("a remote pane needs tty, the file to write to")
		}
		if p.pid <= 0 {
			return fmt.Errorf("a pane needs tty or pid")
		}
		path, err := inpane.TTY(p.pid)
		if err != nil {
			return err
		}
		p.tty = path
	}
	return nil
}

// open opens the pane's tty for writing. A remote pane's is a local file,
// appended to, since one call may write more than once: a restore and
// then the copy's OSC 52.
func (p *paneSpec) open() (*os.File, error) {
	if p.remote {
		return os.OpenFile(p.tty, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	}
	return os.OpenFile(p.tty, os.O_WRONLY, 0)
}

// paneRun holds the flags of one in-pane subcommand.
type paneRun struct {
	opts     *options
	panes    multiFlag
	single   paneSpec
	typed    *string
	key      *string
	modifier *string
	cwd      *string
	session  *string
	block    *string
	begin    *bool
	recover  *bool
	await    *int
	agent    *string
}

func paneCommand(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	r := paneRun{
		opts:     addOptions(fs),
		typed:    fs.String("typed", "", ""),
		key:      fs.String("key", "", ""),
		modifier: fs.String("modifier", "main", ""),
		cwd:      fs.String("cwd", "", ""),
		session:  fs.String("session", "", ""),
		block:    fs.String("block", "", ""),
		begin:    fs.Bool("begin", false, ""),
		recover:  fs.Bool("recover", false, ""),
		await:    fs.Int("await-views", 0, ""),
		agent:    fs.String("agent-file", "", ""),
	}
	fs.Var(&r.panes, "pane", "")
	fs.StringVar(&r.single.tty, "tty", "", "")
	fs.IntVar(&r.single.pid, "pid", 0, "")
	fs.StringVar(&r.single.vtFile, "vt-file", "", "")
	fs.StringVar(&r.single.textFile, "text-file", "", "")
	fs.StringVar(&r.single.currentFile, "current-file", "", "")
	fs.StringVar(&r.single.viewFile, "view-file", "", "")
	fs.IntVar(&r.single.rows, "rows", 0, "")
	fs.IntVar(&r.single.cols, "cols", 0, "")
	fs.BoolVar(&r.single.cursor, "cursor-visible", true, "")
	fs.BoolVar(&r.single.wrap, "wraparound", true, "")
	fs.BoolVar(&r.single.remote, "remote", false, "")
	fs.BoolVar(&r.single.remotePaths, "remote-paths", false, "")
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return err
	}
	var specs []paneSpec
	if len(r.panes) == 0 {
		if r.single.vtFile == "" || r.single.rows <= 0 {
			return fmt.Errorf("--vt-file and --rows are required")
		}
		if r.single.tty == "" && r.single.pid <= 0 {
			return fmt.Errorf("--tty or --pid is required")
		}
		if r.single.remote && r.single.tty == "" {
			return fmt.Errorf("--remote needs --tty, the file to write to")
		}
		specs = []paneSpec{r.single}
	}
	for _, s := range r.panes {
		p, err := parsePaneSpec(s)
		if err != nil {
			return err
		}
		specs = append(specs, p)
	}
	if name == "draw" && *r.await > 0 {
		saved := os.Getenv(awaitEnv)
		if saved == "" {
			return awaitStart(specs)
		}
		if !awaitViews(specs, *r.await, saved) {
			return nil
		}
	}
	for i := range specs {
		if err := specs[i].load(); err != nil {
			return err
		}
		// A first draw, or a restore asked to, picks up a run left on the
		// pane before the hints are found, so they come from the clean
		// screen.
		if (name == "draw" && *r.begin) || (name == "restore" && *r.recover) {
			// For a restore, a run cleared off the alternate screen is the
			// pane put back, not a failure.
			if err := specs[i].recover(); err != nil && !(err == errLeftAlt && name == "restore") {
				return err
			}
			if name == "draw" {
				// A recovered run starts again from the live screen; the
				// rows the pane shows now are that run's frame, not a page
				// of the capture.
				if specs[i].recovered {
					specs[i].leaveAlt, specs[i].alt = specs[i].alt, false
					os.Remove(specs[i].viewFile)
				} else {
					specs[i].locate()
				}
			}
		} else {
			specs[i].modesFromRun()
			if specs[i].alt {
				// The page is on the alternate screen, which the pane's
				// program does not scroll; there is nothing to realign.
				specs[i].current()
			} else {
				specs[i].checkMoved()
			}
		}
	}
	// A first draw also clears what runs on panes closed since left.
	if name == "draw" && *r.begin && !specs[0].remote {
		sweepDeadRuns(specs[0].tty)
	}
	switch name {
	case "draw":
		return r.draw(specs)
	case "press":
		return r.press(specs)
	}
	return r.restore(specs)
}

// overlays builds the shared hint set over the panes.
func (r paneRun) overlays(specs []paneSpec) ([]*ui.Overlay, error) {
	scrs := make([]screen.Screen, len(specs))
	for i, p := range specs {
		scrs[i] = p.scr
	}
	return r.opts.overlays(scrs, "top")
}

// paint draws every pane with the hints that continue typed.
func (r paneRun) paint(specs []paneSpec, ovs []*ui.Overlay, typed string, begin bool) error {
	for i, p := range specs {
		tty, err := p.open()
		if err != nil {
			return err
		}
		var b strings.Builder
		if begin {
			// A recovered pane has the cursor the old run saved; put it
			// back before this run saves it again.
			if p.leaveAlt {
				b.WriteString(inpane.RestoreAlt(p.cursor, p.wrap))
			} else if p.recovered {
				b.WriteString("\x1b8")
			}
			if p.alt {
				b.WriteString(inpane.BeginAlt)
			} else {
				b.WriteString(inpane.Begin)
			}
		}
		ovs[i].Paint(&b, p.rows, p.cols, typed)
		// Back to the cursor Begin saved, so output the pane's program
		// writes while the hints are up lands where it would have anyway.
		// The alternate screen keeps its own cursor.
		if !p.alt {
			b.WriteString("\x1b8")
		}
		_, err = tty.WriteString(b.String())
		tty.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// restoreAll puts every pane back and deletes its capture and run state.
// It carries on past a pane that fails and returns the first error.
func restoreAll(specs []paneSpec) error {
	var first error
	for _, p := range specs {
		if err := p.restore(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// restore repaints the pane as it was and deletes its files. A pane that
// moved on gets back only the rows that still show the frame, and keeps
// its cursor where its program left it.
func (p *paneSpec) restore() error {
	tty, err := p.open()
	if err == nil {
		seq := inpane.Restore(p.scr, p.cursor, p.wrap)
		if p.alt {
			seq = inpane.RestoreAlt(p.cursor, p.wrap)
		} else if p.moved {
			seq = inpane.RestoreRows(p.scr, p.softRows, p.overRows, p.cursor, p.wrap)
		}
		_, err = tty.WriteString(seq)
		tty.Close()
	}
	p.remove()
	return err
}

// anyMoved reports whether a pane of the run wrote output during it.
func anyMoved(specs []paneSpec) bool {
	for _, p := range specs {
		if p.moved {
			return true
		}
	}
	return false
}

// saveAll records every pane's run with the frame just painted.
func saveAll(specs []paneSpec, ovs []*ui.Overlay, typed string) error {
	for i := range specs {
		if err := specs[i].saveRun(ovs[i].Painted(), typed); err != nil {
			return err
		}
	}
	return nil
}

func ttys(specs []paneSpec) []map[string]string {
	out := make([]map[string]string, len(specs))
	for i, p := range specs {
		out[i] = map[string]string{"tty": p.tty}
	}
	return out
}

func (r paneRun) draw(specs []paneSpec) error {
	ovs, err := r.overlays(specs)
	if err != nil {
		return err
	}
	n := 0
	for _, o := range ovs {
		n += len(o.Targets())
	}
	if n > 0 {
		if err := r.paint(specs, ovs, *r.typed, *r.begin); err != nil {
			return err
		}
		if err := saveAll(specs, ovs, *r.typed); err != nil {
			return err
		}
		if *r.agent != "" {
			if err := r.writeAgentFile(specs, ovs); err != nil {
				return err
			}
		}
	} else {
		// Nothing is painted, so a pane that still showed an old run is
		// put back here.
		for i := range specs {
			if specs[i].recovered {
				specs[i].alt = specs[i].leaveAlt
				if err := specs[i].restore(); err != nil {
					return err
				}
			} else if *r.await > 0 {
				// The plugin has had its reply long ago and cannot delete
				// the captures of a run that found nothing.
				specs[i].remove()
			}
		}
	}
	scrolled := 0
	for _, p := range specs {
		if p.alt {
			scrolled++
		}
	}
	result := map[string]any{"tty": specs[0].tty, "panes": ttys(specs), "hints": n, "scrolled": scrolled}
	// The caller starts this program on the remote pane's machine, with the
	// pane's process ID appended, and sends it what draw wrote. The argv
	// comes from here so the plugin holds no shell line.
	for _, p := range specs {
		if p.remote {
			result["writer"] = inpane.WriterCommand()
			result["writer_ready"] = inpane.WriterReady
			result["writer_failed"] = inpane.WriterFailed
			break
		}
	}
	return reply(result)
}

// writeAgentFile hands a run on another machine to the agent there. It
// moves the frame draw wrote for each pane out of the pane's file and
// into one document, with the bytes that put the pane back, every hint,
// and the action of each modifier. The agent then draws, reads the keys,
// and restores with no call to this machine. Every pane must be remote.
func (r paneRun) writeAgentFile(specs []paneSpec, ovs []*ui.Overlay) error {
	type agentPane struct {
		Frame   string `json:"frame"`
		Restore string `json:"restore"`
	}
	type agentTarget struct {
		Hint string `json:"hint"`
		Pane int    `json:"pane"`
		Text string `json:"text"`
	}
	doc := struct {
		Panes   []agentPane       `json:"panes"`
		Targets []agentTarget     `json:"targets"`
		Actions map[string]string `json:"actions"`
	}{Actions: map[string]string{}}
	for i, p := range specs {
		if !p.remote {
			return fmt.Errorf("--agent-file needs remote panes")
		}
		frame, err := os.ReadFile(p.tty)
		if err != nil {
			return err
		}
		os.Remove(p.tty)
		restore := inpane.Restore(p.scr, p.cursor, p.wrap)
		if p.alt {
			restore = inpane.RestoreAlt(p.cursor, p.wrap)
		}
		doc.Panes = append(doc.Panes, agentPane{Frame: string(frame), Restore: restore})
		for _, t := range ovs[i].Targets() {
			doc.Targets = append(doc.Targets, agentTarget{Hint: t.Hint, Pane: i, Text: t.Text})
		}
	}
	for _, m := range []ui.Modifier{ui.Plain, ui.Shift, ui.Ctrl, ui.Alt} {
		doc.Actions[m.String()] = r.opts.action(m)
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(*r.agent, data, 0o600)
}

func (r paneRun) press(specs []paneSpec) error {
	k, err := keyBytes(*r.key, *r.modifier)
	if err != nil {
		return err
	}
	// A run begun with --await-views has no frame until the app has copied
	// the panes' rows. A key before that is ignored. With no frame and
	// nothing waiting, the run found no hints or was called off: it is
	// over, and only the captures are left to delete.
	if _, err := os.Stat(runFile(specs[0].tty)); err != nil {
		if _, err := os.Stat(waitFile(specs[0].tty)); err == nil {
			return reply(map[string]any{"done": false, "typed": *r.typed})
		}
		for _, p := range specs {
			p.remove()
		}
		return reply(map[string]any{"done": true})
	}
	ovs, err := r.overlays(specs)
	if err != nil {
		return err
	}
	// A pane may have written output during the run, such as a spinner or
	// a timer. A letter the user sees on screen still names the same match
	// in the capture, so the key still picks. Only the drawing changes: no
	// repaint over the new output, no flash where the match may have moved.
	moved := anyMoved(specs)
	pane, sel, typed, done := ui.PressSet(ovs, k, *r.typed)
	if !done {
		// The run file keeps the frame that is on screen, so a later
		// restore finds its rows.
		if typed != *r.typed && !moved {
			if err := r.paint(specs, ovs, typed, false); err != nil {
				return err
			}
			if err := saveAll(specs, ovs, typed); err != nil {
				return err
			}
		}
		return reply(map[string]any{"done": false, "typed": typed})
	}
	// A remote pane gets the flash and the restore in one write, after this
	// call returns, so the flash would never show; skip its wait.
	if sel.Target != nil && *r.opts.flash > 0 && !moved && !specs[pane].remote {
		if tty, err := specs[pane].open(); err == nil {
			ovs[pane].Flash(tty, sel.Target)
			tty.Close()
			time.Sleep(time.Duration(*r.opts.flash) * time.Millisecond)
		}
	}
	restoreErr := restoreAll(specs)
	result := map[string]any{"done": true}
	if moved {
		result["changed"] = true
	}
	if sel.Cancelled || sel.Target == nil {
		if restoreErr != nil {
			result["error"] = restoreErr.Error()
		}
		return reply(result)
	}
	result["pane"] = pane
	// Lua pastes through Rex's write method, which needs no rex CLI on the
	// server's PATH. The OSC 52 copy goes to the pane the key was pressed
	// in; any pane of the window reaches the same clipboard.
	paste := func(text string) error { result["paste"] = text; return nil }
	dir := func() string { return *r.cwd }
	osc, err := specs[0].open()
	if err != nil {
		return err
	}
	defer osc.Close()
	setRexTarget(*r.session, *r.block)
	action := r.opts.action(sel.Modifier)
	// A path on another machine would open this machine's file of that
	// name, or its nearest folder. Every pick is copied first, so the path
	// is copied and nothing opens. A URL opens as usual.
	if p := specs[pane]; (p.remote || p.remotePaths) && (action == actionOpen || action == actionReveal) && !namesURL(sel.Target.Text) {
		action = actionCopy
		result["remote_path"] = true
	}
	if err := runAction(action, sel, *r.opts.copyCmd, osc, paste, dir); err != nil {
		result["error"] = err.Error()
	}
	return reply(result)
}

func (r paneRun) restore(specs []paneSpec) error {
	if *r.recover {
		// Only a pane that still showed a leftover run is repainted; the
		// others are as they are, and their new captures go.
		kept := specs[:0]
		for _, p := range specs {
			if p.recovered {
				kept = append(kept, p)
			} else {
				p.remove()
			}
		}
		specs = kept
	} else {
		// A run still waiting for its rows is called off: the background
		// copy sees its mark gone and draws nothing. A pane with no frame
		// has nothing to put back, and repainting it from the capture
		// would cover what it printed since.
		kept := specs[:0]
		for _, p := range specs {
			os.Remove(waitFile(p.tty))
			if _, err := os.Stat(runFile(p.tty)); err == nil {
				kept = append(kept, p)
			} else {
				p.remove()
			}
		}
		specs = kept
	}
	if err := restoreAll(specs); err != nil {
		return err
	}
	return reply(map[string]any{"done": true, "panes": len(specs), "changed": anyMoved(specs)})
}

// keyBytes turns a hint key, a letter and a modifier, into the
// bytes a terminal sends for it, which is what ui.Overlay reads.
func keyBytes(key, modifier string) ([]byte, error) {
	if len(key) != 1 || key[0] < 'a' || key[0] > 'z' {
		return nil, fmt.Errorf("--key must be one letter a-z, got %q", key)
	}
	c := key[0]
	switch modifier {
	case "main", "":
		return []byte{c}, nil
	case "shift":
		return []byte{c - 'a' + 'A'}, nil
	case "ctrl":
		return []byte{c - 'a' + 1}, nil
	case "alt":
		return []byte{0x1b, c}, nil
	}
	return nil, fmt.Errorf("--modifier must be main, shift, ctrl, or alt, got %q", modifier)
}

func reply(v any) error {
	return json.NewEncoder(os.Stdout).Encode(v)
}
