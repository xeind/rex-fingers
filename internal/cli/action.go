package cli

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xeind/rex-fingers/internal/rexcli"
	"github.com/xeind/rex-fingers/internal/ui"
)

// runAction copies the match, then performs the action for the modifier:
// nothing more for :copy:, paste for :paste:, the system opener for
// :open: and :reveal:, or a shell command with the match on its standard
// input. The OSC 52 copy goes to osc; a relative path and a command use
// the directory dir returns.
func runAction(action string, sel ui.Selection, copyCmd string, osc io.Writer, paste func(string) error, dir func() string) error {
	text := sel.Target.Text
	copyErr := copyText(text, copyCmd, osc)
	switch action {
	case "", actionCopy:
		return copyErr
	case actionPaste:
		return paste(text)
	case actionOpen, actionReveal:
		return openTarget(text, localPath(dir()), action == actionReveal)
	}
	cmd := exec.Command("sh", "-c", action)
	cmd.Stdin = strings.NewReader(text)
	cmd.Dir = localPath(dir())
	cmd.Env = append(withRexOnPath(commandEnv(os.Environ())), "MODIFIER="+sel.Modifier.String(), "HINT="+sel.Target.Hint)
	cmd.Stdout = nil
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// withRexOnPath adds the directory of rex to the end of PATH in env. An
// action runs under the Rex server's PATH, /usr/bin:/bin:/usr/sbin:/sbin
// on a Mac, which holds no rex; with it there, an action can call rex,
// such as rex split.
func withRexOnPath(env []string) []string {
	rex := rexcli.Binary()
	if !filepath.IsAbs(rex) {
		return env
	}
	dir := filepath.Dir(rex)
	out := append([]string(nil), env...)
	for i, kv := range out {
		if value, ok := strings.CutPrefix(kv, "PATH="); ok {
			if !slices.Contains(filepath.SplitList(value), dir) {
				out[i] = kv + string(filepath.ListSeparator) + dir
			}
			return out
		}
	}
	return append(out, "PATH="+dir)
}

// localPath turns the directory Rex reports for a pane into a path. Rex
// gives a file:// URL, with a host and percent escapes, when the shell
// sends OSC 7, and a plain path otherwise.
func localPath(pwd string) string {
	if !strings.HasPrefix(pwd, "file://") {
		return pwd
	}
	u, err := url.Parse(pwd)
	if err != nil {
		return ""
	}
	return u.Path
}

// commandEnv returns env with a UTF-8 locale added when none is set. The
// Rex server runs the in-pane subcommands with no LANG, and pbcopy then
// reads its input as Mac Roman, so "…" lands on the clipboard as "‚Ä¶".
func commandEnv(env []string) []string {
	vars := map[string]string{}
	for _, kv := range env {
		if name, value, ok := strings.Cut(kv, "="); ok {
			vars[name] = value
		}
	}
	// The first of these that is set decides the character encoding.
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToLower(vars[name]); v != "" {
			if strings.Contains(v, "utf-8") || strings.Contains(v, "utf8") {
				return env
			}
			break
		}
	}
	return append(append([]string(nil), env...), "LANG=en_US.UTF-8")
}

// copyText puts text on the clipboard with the copy command, and also
// writes it with OSC 52 to osc for terminals that forward that to the
// clipboard.
func copyText(text, command string, osc io.Writer) error {
	fmt.Fprintf(osc, "\x1b]52;c;%s\a", base64.StdEncoding.EncodeToString([]byte(text)))
	argv := copyCommand(command)
	if argv == nil {
		return fmt.Errorf("no clipboard command found; pass --copy-command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = strings.NewReader(text)
	cmd.Env = commandEnv(os.Environ())
	return cmd.Run()
}

func copyCommand(command string) []string {
	if command != "" {
		return []string{"sh", "-c", command}
	}
	candidates := [][]string{{"pbcopy"}, {"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	for _, c := range candidates {
		if _, err := exec.LookPath(c[0]); err == nil {
			return c
		}
	}
	return nil
}

// pasteCommand returns the command that prints the clipboard, the reverse
// of copyCommand.
func pasteCommand() []string {
	candidates := [][]string{{"pbpaste"}, {"wl-paste", "--no-newline"}, {"xclip", "-selection", "clipboard", "-o"}, {"xsel", "--clipboard", "--output"}}
	for _, c := range candidates {
		if _, err := exec.LookPath(c[0]); err == nil {
			return c
		}
	}
	return nil
}

// readClipboard returns the text on the clipboard. The rows a scrolled
// pane shows reach this program that way; see await.go. Only text is
// read, so a copied image is lost when the clipboard is put back.
func readClipboard() (string, error) {
	argv := pasteCommand()
	if argv == nil {
		return "", fmt.Errorf("no command found that reads the clipboard")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = commandEnv(os.Environ())
	text, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", argv[0], err)
	}
	return string(text), nil
}

// writeClipboard puts text on the clipboard of this machine, whatever
// --copy-command says: that command may send a pick somewhere else.
func writeClipboard(text string) error {
	argv := copyCommand("")
	if argv == nil {
		return fmt.Errorf("no clipboard command found")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = strings.NewReader(text)
	cmd.Env = commandEnv(os.Environ())
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", argv[0], err)
	}
	return nil
}
