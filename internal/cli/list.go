package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/xeind/rex-fingers/internal/inpane"
	"github.com/xeind/rex-fingers/internal/screen"
	"github.com/xeind/rex-fingers/internal/ui"
)

// matchList is what matches prints: the text of each match on the pane's
// screen, once each, in hint order. The plugin shows it as a list where
// keys typed into the pane cannot pick a hint. Items holds the same
// matches, in the same order, as rows of rex.ui.pick; a plugin older than
// Items reads Matches.
type matchList struct {
	Matches []string   `json:"matches"`
	Items   []listItem `json:"items"`
}

// listItem is one row of rex.ui.pick. The pick comes back as its ID, the
// match's text. Subtitle is the line the match came from, left out when
// the match is the whole line; Detail and Icon say what kind it is.
type listItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Detail   string `json:"detail"`
	Icon     string `json:"icon"`
}

var (
	resumeText = regexp.MustCompile(`^(claude|copilot|gemini|vibe|pi|crush|codex|agy|opencode|opencode-native|opencode2-node) `)
	hashText   = regexp.MustCompile(`^[0-9a-f]{7,128}$`)
	ipText     = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
)

// describe names the kind of a match by its text, as the list shows it:
// a word for the row's far end and one of the icons rex.ui.pick knows.
func describe(text string) (detail, icon string) {
	switch {
	case resumeText.MatchString(text):
		return "resume", "terminal"
	case namesURL(text):
		return "URL", "globe"
	case hashText.MatchString(text):
		return "hash", "branch"
	case ipText.MatchString(text):
		return "IP", "server"
	case strings.Contains(text, "/"):
		return "path", "document"
	}
	return "match", "tag"
}

// sourceLine is the screen row a match starts on, trimmed and cut to 100
// characters, or "" when that row holds nothing but the match.
func sourceLine(scr screen.Screen, t ui.Target) string {
	if t.Row < 0 || t.Row >= len(scr.Lines) {
		return ""
	}
	line := strings.TrimSpace(scr.Lines[t.Row].Text)
	if line == t.Text || strings.HasPrefix(t.Text, line) {
		return ""
	}
	if r := []rune(line); len(r) > 100 {
		line = string(r[:99]) + "…"
	}
	return line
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
	list := matchList{Matches: []string{}, Items: []listItem{}}
	seen := map[string]bool{}
	for _, t := range overlay.Targets() {
		if !seen[t.Text] {
			seen[t.Text] = true
			list.Matches = append(list.Matches, t.Text)
			detail, icon := describe(t.Text)
			list.Items = append(list.Items, listItem{ID: t.Text, Title: t.Text, Subtitle: sourceLine(scr, t), Detail: detail, Icon: icon})
			if len(list.Matches) >= maxListItems {
				break
			}
		}
	}
	return json.NewEncoder(out).Encode(list)
}

// copyMatch acts on one match picked from the list as a hint with the
// same modifier would: it copies the match with the clipboard command of
// this machine and with OSC 52 into the pane's tty, which reaches the
// clipboard of an app on another machine, then runs the modifier's
// action. It prints one JSON object: paste, the text for the plugin to
// write into the pane, and remote_path, when a path on another machine
// was copied instead of opened.
func copyMatch(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("copy", flag.ContinueOnError)
	text := fs.String("text", "", "")
	pid := fs.Int("pid", 0, "")
	modifier := fs.String("modifier", "main", "")
	cwd := fs.String("cwd", "", "")
	remotePaths := fs.Bool("remote-paths", false, "")
	session := fs.String("session", "", "")
	block := fs.String("block", "", "")
	opts := addOptions(fs)
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *text == "" {
		return fmt.Errorf("--text is required")
	}
	mods := map[string]ui.Modifier{"main": ui.Plain, "shift": ui.Shift, "ctrl": ui.Ctrl, "alt": ui.Alt}
	mod, ok := mods[*modifier]
	if !ok {
		return fmt.Errorf("--modifier must be main, shift, ctrl, or alt, got %q", *modifier)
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
	result := map[string]any{}
	action := opts.action(mod)
	// As in press: a path on another machine would open this machine's
	// file of that name, so it is copied, and nothing opens.
	if *remotePaths && (action == actionOpen || action == actionReveal) && !namesURL(*text) {
		action = actionCopy
		result["remote_path"] = true
	}
	// An action command, such as rex split, acts on the pane the list
	// was for, as after a hint.
	setRexTarget(*session, *block)
	sel := ui.Selection{Target: &ui.Target{Text: *text}, Modifier: mod}
	paste := func(s string) error { result["paste"] = s; return nil }
	if err := runAction(action, sel, *opts.copyCmd, osc, paste, func() string { return *cwd }); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}
