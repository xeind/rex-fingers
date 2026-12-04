package ui

import "strings"

// handle applies one key press. It returns the selection and true when the
// run is over.
func (o *Overlay) handle(k []byte) (Selection, bool) {
	_, sel, typed, done := PressSet([]*Overlay{o}, k, o.typed)
	o.typed = typed
	return sel, done
}

// PressSet applies one key to a set of overlays that share one hint list,
// as NewSet builds. It returns the index of the overlay that holds the
// picked match, the selection, the letters typed now, and whether the
// run is over. A hint that no overlay continues clears the typed letters.
func PressSet(ovs []*Overlay, k []byte, typed string) (int, Selection, string, bool) {
	if len(k) == 0 {
		return -1, Selection{}, typed, false
	}
	c := k[0]
	mod := Plain
	// Alt sends an escape before the letter; a lone escape leaves. Other
	// escape sequences (focus reports, mouse reports, CSI keys) are ignored.
	if c == 0x1b {
		if len(k) == 1 {
			return -1, Selection{Cancelled: true}, typed, true
		}
		if len(k) == 2 && k[1] >= 'a' && k[1] <= 'z' {
			c, mod = k[1], Alt
		} else {
			return -1, Selection{}, typed, false
		}
	}
	switch {
	case c == 0x03 || c == 'q':
		return -1, Selection{Cancelled: true}, typed, true
	case c == 0x7f || c == 0x08:
		if typed != "" {
			typed = typed[:len(typed)-1]
		}
		return -1, Selection{}, typed, false
	}
	var letter byte
	switch {
	case c >= 'a' && c <= 'z':
		letter = c
	case c >= 'A' && c <= 'Z':
		letter, mod = c+('a'-'A'), Shift
	case c >= 1 && c <= 26:
		letter, mod = c+('a'-1), Ctrl
	default:
		return -1, Selection{}, typed, false
	}
	if !strings.ContainsRune(ovs[0].opts.Alphabet, rune(letter)) {
		return -1, Selection{}, typed, false
	}
	typed += string(letter)
	any := false
	for i, o := range ovs {
		for j := range o.targets {
			if o.targets[j].Hint == typed {
				return i, Selection{Target: &o.targets[j], Modifier: mod}, typed, true
			}
			if strings.HasPrefix(o.targets[j].Hint, typed) {
				any = true
			}
		}
	}
	if !any {
		typed = ""
	}
	return -1, Selection{}, typed, false
}
