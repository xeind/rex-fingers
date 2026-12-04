package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/xeind/rex-fingers/internal/screen"
)

// locate finds the rows the pane shows, given in viewFile, in the capture.
// When they are a page above the live screen, that page is the one hinted,
// on the alternate screen.
func (p *paneSpec) locate() {
	if p.viewFile == "" {
		return
	}
	view, err := os.ReadFile(p.viewFile)
	os.Remove(p.viewFile)
	if err != nil {
		return
	}
	p.offset = findOffset(screen.Texts(p.data), string(view), p.rows)
	p.alt = p.offset > 0
	p.setPage()
}

// findOffset returns how many rows above the last row of lines the page
// of rows rows that shows view ends, or 0, the live screen, when view is
// found nowhere. view is the page as the app copies it: a
// wrapped line may come as one line and blank rows at the foot may be
// missing, so the two are compared without spaces or line breaks.
func findOffset(lines []string, view string, rows int) int {
	if rows <= 0 || len(lines) <= rows {
		return 0
	}
	// The capture's text holds no zero-width characters, such as a
	// variation selector or a combining mark; screen.Parse drops them. The
	// copy keeps them, so they go too.
	squash := func(s string) string {
		var b strings.Builder
		for _, r := range s {
			if r > ' ' && r != 0x7f && runewidth.RuneWidth(r) > 0 {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	want := squash(view)
	if want == "" {
		return 0
	}
	// Each line is squashed once, and a page is matched row by row against
	// want, so a long scrollback costs one pass and not rows passes.
	flat := make([]string, len(lines))
	for i, l := range lines {
		flat[i] = squash(l)
	}
	// The same rows may stand in several places, as after a command run
	// twice, and a blank row at the edge of the view lets the page start a
	// row early or late. Among the pages that read the same, the one whose
	// rows line up with the lines of view wins, then the one nearest the
	// live screen. The live screen itself, k = 0, is tried first, which
	// keeps a pane that is not scrolled on the in-place path.
	copied := strings.Split(view, "\n")
	for i, l := range copied {
		copied[i] = squash(l)
	}
	found, best := 0, -1
	for k := 0; k+rows <= len(lines); k++ {
		end := len(lines) - k
		page := flat[end-rows : end]
		rest := want
		for _, row := range page {
			if !strings.HasPrefix(rest, row) {
				rest = "\x00"
				break
			}
			rest = rest[len(row):]
		}
		if rest != "" {
			continue
		}
		aligned := 0
		for i := 0; i < len(page) && i < len(copied); i++ {
			if page[i] == copied[i] {
				aligned++
			}
		}
		if aligned > best {
			found, best = k, aligned
		}
	}
	return found
}

// showsPainted reports whether the screen's text is the painted frame,
// row for row, trailing blanks aside.
func showsPainted(scr screen.Screen, painted []string) bool {
	rows := make([]string, len(scr.Lines))
	for i, l := range scr.Lines {
		rows[i] = l.Text
	}
	return sameRows(rows, painted)
}

func sameRows(have, want []string) bool {
	if len(want) == 0 {
		return false
	}
	for i := 0; i < len(want) || i < len(have); i++ {
		var h, w string
		if i < len(have) {
			h = strings.TrimRight(have[i], " ")
		}
		if i < len(want) {
			w = strings.TrimRight(want[i], " ")
		}
		if h != w {
			return false
		}
	}
	return true
}

// current returns the pane's screen rows from the VT the caller captured,
// and deletes the file. Nil without one. The text format drops blank rows
// at the foot of the screen, so its last rows would reach into the
// scrollback; the VT keeps every screen row.
func (p *paneSpec) current() []screen.Line {
	if p.currentFile == "" {
		return nil
	}
	data, err := os.ReadFile(p.currentFile)
	os.Remove(p.currentFile)
	if err != nil {
		return nil
	}
	return screen.Parse(string(data), p.rows).Lines
}

// checkMoved compares the pane's current text with the frame the run
// painted. When they differ the pane wrote output during the run: moved
// is set, softRows says which rows can still be put back whole, and
// overRows says what to write over the rows the program wrote into.
func (p *paneSpec) checkMoved() {
	lines := p.current()
	if lines == nil {
		return
	}
	data, err := os.ReadFile(runFile(p.tty))
	if err != nil {
		return
	}
	cur := make([]string, len(lines))
	for i, l := range lines {
		cur[i] = l.Text
	}
	var st runState
	if json.Unmarshal(data, &st) != nil || sameRows(cur, st.Painted) {
		return
	}
	p.moved = true
	var k int
	p.softRows, k = alignRows(cur, st.Painted)
	p.overRows = writtenRows(lines, st.Painted, p.scr, k, p.softRows)
}

// alignRows finds how far the pane scrolled, the offset k at which the
// most non-blank painted rows reappear in the current rows, and returns
// the screen rows that still show a painted row, mapped to that row's
// index in the snapshot, and k. Blank rows take no part: they match
// anywhere.
func alignRows(cur, painted []string) (map[int]int, int) {
	trim := func(s string) string { return strings.TrimRight(s, " ") }
	best, bestK := 0, 0
	for k := 0; k < len(painted); k++ {
		n := 0
		for i := 0; i+k < len(painted) && i < len(cur); i++ {
			if w := trim(painted[i+k]); w != "" && w == trim(cur[i]) {
				n++
			}
		}
		if n > best {
			best, bestK = n, k
		}
	}
	rows := map[int]int{}
	for i := 0; i+bestK < len(painted) && i < len(cur); i++ {
		if w := trim(painted[i+bestK]); w != "" && w == trim(cur[i]) {
			rows[i] = i + bestK
		}
	}
	return rows, bestK
}

// writtenRows finds the rows the pane's program wrote into without
// replacing them, such as a prompt row with a typed character. Such a row
// differs from the painted row, so alignRows leaves it out, and it kept
// its hint letters. For each one it returns VT that puts the captured
// cells back over the columns that still show the paint, and writes
// nowhere else, so what the program added stays as the program drew it.
//
// A row qualifies when it still shows at least half of the painted row's
// non-blank cells and at least one hint cell, a column where the paint
// differs from the capture. A row with less in common is new output, and
// a row with no hint cell left was redrawn by its program; both stay as
// they are. rows holds the rows alignRows found, at scroll offset k.
func writtenRows(lines []screen.Line, painted []string, scr screen.Screen, k int, rows map[int]int) map[int]string {
	over := map[int]string{}
	for i := 0; i+k < len(painted) && i+k < len(scr.Lines) && i < len(lines); i++ {
		if _, same := rows[i]; same {
			continue
		}
		was := scr.Lines[i+k]
		changed, kept, total := lines[i].Diff(painted[i+k])
		if total == 0 || kept*2 < total {
			continue
		}
		hints, _, _ := was.Diff(painted[i+k])
		if !anyOutside(hints, changed) {
			continue
		}
		var b strings.Builder
		from := 0
		width := was.Column(len(was.Cells))
		for _, run := range append(changed, [2]int{width, width}) {
			if to := min(run[0], width); to > from {
				fmt.Fprintf(&b, "\x1b[%d;%dH%s", i+1, from+1, was.Slice(from, to))
			}
			from = max(from, run[1])
		}
		over[i] = b.String()
	}
	return over
}

// anyOutside reports whether a column of runs lies in none of the ranges
// of other. Both are sorted column ranges, end not included.
func anyOutside(runs, other [][2]int) bool {
	for _, r := range runs {
		for c := r[0]; c < r[1]; c++ {
			inside := false
			for _, o := range other {
				if c >= o[0] && c < o[1] {
					inside = true
					break
				}
			}
			if !inside {
				return true
			}
		}
	}
	return false
}
