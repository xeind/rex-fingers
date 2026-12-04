package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xeind/rex-fingers/internal/inpane"
)

// runState is what draw leaves beside a pane's capture, so a later call
// can tell whether the pane still shows the hints and put it back.
type runState struct {
	VT      string   `json:"vt"`
	Text    string   `json:"text,omitempty"`
	Rows    int      `json:"rows"`
	Cols    int      `json:"cols"`
	Cursor  bool     `json:"cursor"`
	Wrap    bool     `json:"wrap"`
	Typed   string   `json:"typed"`
	Painted []string `json:"painted"`
	// Offset and Alt say which page the run hinted and that it is on the
	// alternate screen, so press and restore act on the same page.
	Offset int  `json:"offset,omitempty"`
	Alt    bool `json:"alt,omitempty"`
}

// runFile names the state file of the run on a tty. One tty has one pane,
// so one run at a time.
func runFile(tty string) string {
	return filepath.Join(os.TempDir(), "rex-fingers-"+filepath.Base(tty)+".run.json")
}

func (p *paneSpec) saveRun(painted []string, typed string) error {
	data, err := json.Marshal(runState{VT: p.vtFile, Text: p.textFile, Rows: p.rows, Cols: p.cols,
		Cursor: p.cursor, Wrap: p.wrap, Typed: typed, Painted: painted, Offset: p.offset, Alt: p.alt})
	if err != nil {
		return err
	}
	return os.WriteFile(runFile(p.tty), data, 0o600)
}

// remove deletes the pane's capture and run state.
func (p *paneSpec) remove() {
	os.Remove(p.vtFile)
	if p.textFile != "" {
		os.Remove(p.textFile)
	}
	os.Remove(runFile(p.tty))
}

// errLeftAlt reports that a leftover run was cleared off the alternate
// screen and the capture in hand is stale.
var errLeftAlt = fmt.Errorf("cleared a run left on the alternate screen; press the key again")

// recover looks for a run left on the pane's tty. When the pane still
// shows what that run painted, its capture is the pane as it was: it
// takes the place of the new capture, under the new paths, with the modes
// the pane had, and recovered is set. Otherwise the leftover is dropped.
func (p *paneSpec) recover() error {
	path := runFile(p.tty)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	os.Remove(path)
	var st runState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil
	}
	// A capture written over the old one, which only a hand-run test
	// does, is the painted frame and cannot stand for the pane as it was.
	if st.VT == p.vtFile {
		return nil
	}
	if !showsPainted(p.scr, st.Painted) {
		os.Remove(st.VT)
		if st.Text != "" {
			os.Remove(st.Text)
		}
		if st.Alt {
			// The run's frame is gone, but the pane may still be on the
			// alternate screen with the cursor hidden. Leave it. The new
			// capture was then taken of that screen, not of the pane, so
			// no run can start from it.
			if tty, err := p.open(); err == nil {
				tty.WriteString(inpane.RestoreAlt(st.Cursor, st.Wrap))
				tty.Close()
			}
			return errLeftAlt
		}
		return nil
	}
	if err := os.Rename(st.VT, p.vtFile); err != nil {
		return err
	}
	if st.Text != "" && p.textFile != "" {
		if err := os.Rename(st.Text, p.textFile); err != nil {
			return err
		}
	} else {
		os.Remove(st.Text)
		os.Remove(p.textFile)
		p.textFile = ""
	}
	// The stale frame hides the cursor and stops autowrap, so the modes
	// read now are the run's, not the pane's.
	p.cursor, p.wrap = st.Cursor, st.Wrap
	p.recovered = true
	p.alt = st.Alt
	return p.load()
}

// modesFromRun takes the pane's cursor and autowrap modes, and the page
// the run hinted, from its run state. The flags carry what the caller read
// when the run began, which is the painted frame's modes when a recovered
// run began it; the state holds the pane's own.
func (p *paneSpec) modesFromRun() {
	data, err := os.ReadFile(runFile(p.tty))
	if err != nil {
		return
	}
	var st runState
	if json.Unmarshal(data, &st) == nil {
		p.cursor, p.wrap = st.Cursor, st.Wrap
		p.offset, p.alt = st.Offset, st.Alt
		p.setPage()
	}
}
