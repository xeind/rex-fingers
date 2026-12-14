package cli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// colorSlots maps the color names tmux-fingers styles use to palette
// slots 0 to 15, which the theme fills in.
var colorSlots = map[string]int{
	"black": 0, "red": 1, "green": 2, "yellow": 3, "blue": 4, "magenta": 5, "cyan": 6, "white": 7,
	"brightblack": 8, "brightred": 9, "brightgreen": 10, "brightyellow": 11,
	"brightblue": 12, "brightmagenta": 13, "brightcyan": 14, "brightwhite": 15,
}

// attributeSGR maps the attributes of a tmux style to their SGR numbers.
var attributeSGR = map[string]string{
	"bold": "1", "bright": "1", "dim": "2", "italics": "3", "italic": "3",
	"underscore": "4", "underline": "4", "blink": "5", "reverse": "7",
}

var sgrOnly = regexp.MustCompile(`^[0-9]+(;[0-9]+)*$`)

// parseStyle turns a style into SGR parameters. It takes SGR as it is,
// such as 1;38;5;3, or a tmux-fingers style such as fg=yellow,bold:
// fg= and bg= with a color name, brightred, colour0 to colour255, or
// default, and the attributes bold, dim, italics, underscore, blink, and
// reverse, separated by commas or spaces. Every color is a palette slot,
// so the theme decides how it looks. "" stays "", the default style.
func parseStyle(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || sgrOnly.MatchString(s) {
		return s, nil
	}
	var sgr []string
	for _, word := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ',' || r == ' ' }) {
		key, value, isColor := strings.Cut(word, "=")
		if !isColor {
			code, ok := attributeSGR[word]
			if !ok {
				return "", fmt.Errorf("style %q: unknown attribute %q", s, word)
			}
			sgr = append(sgr, code)
			continue
		}
		if key != "fg" && key != "bg" {
			return "", fmt.Errorf("style %q: %q is neither fg= nor bg=", s, word)
		}
		code, err := colorSGR(key == "bg", value)
		if err != nil {
			return "", fmt.Errorf("style %q: %v", s, err)
		}
		sgr = append(sgr, code)
	}
	return strings.Join(sgr, ";"), nil
}

// colorSGR returns the SGR numbers for one fg= or bg= color.
func colorSGR(background bool, name string) (string, error) {
	base := "38"
	if background {
		base = "48"
	}
	if name == "default" {
		return map[bool]string{false: "39", true: "49"}[background], nil
	}
	if strings.HasPrefix(name, "#") {
		return "", fmt.Errorf("%q is a fixed color; use a palette color, such as red or colour208, so the theme applies", name)
	}
	name = strings.ReplaceAll(name, "-", "")
	slot, ok := colorSlots[name]
	if !ok {
		number, isNumber := strings.CutPrefix(name, "colour")
		if !isNumber {
			number, isNumber = strings.CutPrefix(name, "color")
		}
		n, err := strconv.Atoi(number)
		if !isNumber || err != nil || n < 0 || n > 255 {
			return "", fmt.Errorf("unknown color %q; use a name such as red or brightblue, or colour0 to colour255", name)
		}
		slot = n
	}
	return base + ";5;" + strconv.Itoa(slot), nil
}
