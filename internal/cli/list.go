package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/screen"
)

// matchList is what matches prints: the text of each match on the pane's
// screen, once each, in hint order. The plugin shows it as a list where
// keys typed into the pane cannot pick a hint.
type matchList struct {
	Matches []string `json:"matches"`
}

// matches prints the matches of a captured screen as one JSON object.
func matches(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("matches", flag.ContinueOnError)
	vtFile := fs.String("vt-file", "", "")
	textFile := fs.String("text-file", "", "")
	rows := fs.Int("rows", 0, "")
	cols := fs.Int("cols", 0, "")
	opts := addOptions(fs)
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return err
	}
	defer os.Remove(*vtFile)
	defer os.Remove(*textFile)
	vt, err := os.ReadFile(*vtFile)
	if err != nil {
		return err
	}
	scr := screen.Parse(string(vt), *rows)
	if text, err := os.ReadFile(*textFile); err == nil {
		scr.Join(*cols, string(text))
	}
	overlay, err := opts.overlay(scr, "top")
	if err != nil {
		return err
	}
	// rex.ui.pick accepts at most 2,000 items.
	const maxListItems = 2000
	list := matchList{Matches: []string{}}
	seen := map[string]bool{}
	for _, t := range overlay.Targets() {
		if !seen[t.Text] {
			seen[t.Text] = true
			list.Matches = append(list.Matches, t.Text)
			if len(list.Matches) >= maxListItems {
				break
			}
		}
	}
	return json.NewEncoder(out).Encode(list)
}

// copyMatch copies one match picked from the list: with the clipboard
// command of this machine, and with OSC 52 into the pane's tty, which
// reaches the clipboard of an app on another machine.
func copyMatch(args []string) error {
	fs := flag.NewFlagSet("copy", flag.ContinueOnError)
	text := fs.String("text", "", "")
	pid := fs.Int("pid", 0, "")
	copyCmd := fs.String("copy-command", "", "")
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *text == "" {
		return fmt.Errorf("--text is required")
	}
	// The process may have ended while the list was up; the clipboard
	// command still copies.
	var osc io.Writer = io.Discard
	if *pid != 0 {
		if path, err := inpane.TTY(*pid); err == nil {
			if tty, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
				defer tty.Close()
				osc = tty
			}
		}
	}
	return copyText(*text, *copyCmd, osc)
}
