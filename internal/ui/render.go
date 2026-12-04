package ui

import (
	"fmt"
	"io"
	"strings"
)

// Paint draws the captured screen with the hints that start with typed onto a
// terminal of rows by cols cells, without reading keys. The in-pane mode
// uses it to draw into the target pane's own tty.
func (o *Overlay) Paint(w io.Writer, rows, cols int, typed string) {
	o.out, o.rows, o.cols, o.typed = w, rows, cols, typed
	o.draw()
}

// offset is the first captured row shown on the overlay.
func (o *Overlay) offset() int {
	extra := len(o.scr.Lines) - o.rows
	if extra <= 0 || o.opts.Align == "top" {
		return 0
	}
	if o.opts.Align == "text" {
		for i := len(o.scr.Lines) - 1; extra > 0 && strings.TrimSpace(o.scr.Lines[i].Text) == ""; i-- {
			extra--
		}
	}
	return extra
}

func (o *Overlay) draw() {
	// One write, no full-screen clear: each row is overwritten in place
	// and cleared to its end, so a redraw never shows a blank frame.
	var b strings.Builder
	b.WriteString("\x1b[H\x1b[0m")
	off := o.offset()
	drawn, full := 0, false
	for i := off; i < len(o.scr.Lines) && i-off < o.rows; i++ {
		if i > off {
			b.WriteString("\r\n")
		}
		line := o.scr.Lines[i]
		b.WriteString("\x1b[0m")
		b.WriteString(o.backdrop(line.VT))
		b.WriteString("\x1b[0m")
		// After a row that fills the width the cursor is still on the
		// last column while autowrap is off, so erasing to the end of
		// the line would take that cell. A full row has nothing to erase.
		full = line.Column(len(line.Cells)) >= o.cols
		if !full {
			b.WriteString("\x1b[K")
		}
		drawn++
	}
	// The rows below the last one drawn are erased. After a full row the
	// cursor is on that row's last cell, and erasing from there would take
	// the cell: a prompt with a clock at the right edge lost its last
	// digit. So the erase starts on the next row, and when the full row is
	// the last row of the pane there is nothing below to erase.
	b.WriteString("\x1b[0m")
	switch {
	case !full:
		b.WriteString("\x1b[J")
	case drawn < o.rows:
		b.WriteString("\r\n\x1b[J")
	}
	for _, t := range o.targets {
		if !strings.HasPrefix(t.Hint, o.typed) {
			continue
		}
		if t.Row-off < 0 || t.Row-off >= o.rows {
			continue
		}
		// The hint covers the first or last cells of the match; the rest
		// of the match is drawn highlighted, one row at a time when the
		// match spans wrapped rows. Widths are kept so nothing shifts. In
		// gutter mode the hint takes the blank cells before the match
		// instead, when there are enough, and the whole match stays
		// readable.
		p := o.place(t)
		o.hint(&b, p.row-off, o.scr.Lines[p.row].Column(p.cell), t.Hint, p.width)
		for _, s := range t.segments() {
			from, to := p.uncovered(s)
			o.highlight(&b, off, s, from, to, o.opts.Style.Highlight)
		}
	}
	io.WriteString(o.out, b.String())
}

// segments returns the rows of the match; an older Target without them
// is its first row.
func (t Target) segments() []Segment {
	if len(t.Segments) == 0 {
		return []Segment{{t.Row, t.Cell, t.Span}}
	}
	return t.Segments
}

// placement says where the hint of a target is drawn: it replaces covered
// cells from cell on row, and is width columns wide.
type placement struct {
	row, cell, covered, width int
}

// uncovered returns the cells of segment s that the hint does not cover,
// as a range from, to. The hint sits at the start or the end of the
// match, or outside it, never in the middle.
func (p placement) uncovered(s Segment) (from, to int) {
	from, to = 0, s.Span
	if s.Row != p.row {
		return
	}
	end := p.cell + p.covered
	if p.cell <= s.Cell && end > s.Cell {
		from = end - s.Cell
	}
	if p.cell < s.Cell+s.Span && end >= s.Cell+s.Span {
		to = p.cell - s.Cell
	}
	return
}

// place decides where the hint of t goes for the hint position. Gutter
// with no room before the match falls back to the end of the match, where
// it hides less than the start would, unless the match reaches the right
// edge; then the start it is.
func (o *Overlay) place(t Target) placement {
	segs := t.segments()
	position := o.opts.HintPosition
	if position == "gutter" {
		if start, ok := o.gutter(t); ok {
			return placement{t.Row, start, len(t.Hint), len(t.Hint)}
		}
		last := segs[len(segs)-1]
		position = "right"
		if o.scr.Lines[last.Row].Column(last.Cell+last.Span) >= o.cols {
			position = "left"
		}
	}
	if position == "right" {
		last := segs[len(segs)-1]
		line := o.scr.Lines[last.Row]
		width, covered := 0, 0
		for width < len(t.Hint) && covered < last.Span {
			width += line.Cells[last.Cell+last.Span-1-covered].Width
			covered++
		}
		return placement{last.Row, last.Cell + last.Span - covered, covered, width}
	}
	first := segs[0]
	line := o.scr.Lines[first.Row]
	width, covered := 0, 0
	for width < len(t.Hint) && covered < first.Span {
		width += line.Cells[first.Cell+covered].Width
		covered++
	}
	return placement{first.Row, first.Cell, covered, width}
}

// Painted returns the text of each row as the last Paint or draw left it:
// the screen's text with the hints that start with typed in place, one
// string per row of the terminal. The in-pane mode saves it to tell later
// whether a pane still shows the hints.
func (o *Overlay) Painted() []string {
	off := o.offset()
	rows := make([][]rune, o.rows)
	for i := range rows {
		if off+i < len(o.scr.Lines) {
			rows[i] = []rune(o.scr.Lines[off+i].Text)
		}
	}
	for _, t := range o.targets {
		if !strings.HasPrefix(t.Hint, o.typed) || t.Row-off < 0 || t.Row-off >= o.rows {
			continue
		}
		p := o.place(t)
		// The hint letters, padded to the width of the cells they cover,
		// replace those cells.
		cells := make([]rune, 0, p.width)
		cells = append(cells, []rune(t.Hint)...)
		for len(cells) < p.width {
			cells = append(cells, ' ')
		}
		row := rows[p.row-off]
		row = append(append(append([]rune{}, row[:p.cell]...), cells...), row[p.cell+p.covered:]...)
		rows[p.row-off] = row
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = strings.TrimRight(string(r), " ")
	}
	return out
}

// Flash redraws the match t in reverse video on w, as feedback that it
// was picked. Reverse video is an attribute, not a colour, so it follows
// the theme like the styles do.
func (o *Overlay) Flash(w io.Writer, t *Target) {
	var b strings.Builder
	off := o.offset()
	for _, s := range t.segments() {
		o.highlight(&b, off, s, 0, s.Span, "7")
	}
	io.WriteString(w, b.String())
}

// hint writes the hint letters at a screen row and column, padded to
// width cells so a wide character under it is fully covered.
func (o *Overlay) hint(b *strings.Builder, row, col int, hint string, width int) {
	fmt.Fprintf(b, "\x1b[%d;%dH\x1b[0m\x1b[%sm%s", row+1, col+1, o.opts.Style.Hint, hint)
	for p := len(hint); p < width; p++ {
		b.WriteByte(' ')
	}
	b.WriteString("\x1b[0m")
}

// highlight redraws cells from through to of a segment in an SGR style,
// skipping a segment that is off the visible rows.
func (o *Overlay) highlight(b *strings.Builder, off int, s Segment, from, to int, style string) {
	row := s.Row - off
	if row < 0 || row >= o.rows || from >= to {
		return
	}
	line := o.scr.Lines[s.Row]
	fmt.Fprintf(b, "\x1b[%d;%dH\x1b[0m\x1b[%sm", row+1, line.Column(s.Cell+from)+1, style)
	for _, c := range line.Cells[s.Cell+from : s.Cell+to] {
		b.WriteRune(c.Rune)
	}
	b.WriteString("\x1b[0m")
}

// gutter returns the cell where the hint of t starts when it fits in the
// blank cells just before the match. It needs HintPosition "gutter", one
// blank cell per hint letter, and none of those cells inside another
// match on the row. Otherwise place falls back to "right" (or "left" at
// the right edge).
func (o *Overlay) gutter(t Target) (int, bool) {
	if o.opts.HintPosition != "gutter" {
		return 0, false
	}
	start := t.Cell - len(t.Hint)
	if start < 0 {
		return 0, false
	}
	cells := o.scr.Lines[t.Row].Cells
	for _, c := range cells[start:t.Cell] {
		if c.Rune != ' ' {
			return 0, false
		}
	}
	for _, u := range o.targets {
		if u.Row == t.Row && u.Cell < t.Cell && u.Cell+u.Span > start {
			return 0, false
		}
	}
	return start, true
}

// backdrop dims a captured line. Every style reset in the line is replaced
// by a reset that turns dim back on, so the whole line stays faint and
// the hints drawn over it stand out.
func (o *Overlay) backdrop(vt string) string {
	if o.opts.NoDim {
		return vt
	}
	vt = strings.ReplaceAll(vt, "\x1b[0m", "\x1b[0;2m")
	vt = strings.ReplaceAll(vt, "\x1b[m", "\x1b[0;2m")
	return "\x1b[2m" + vt
}
