package cli

import (
	"strings"
	"testing"
)

// A style is written as tmux-fingers writes it, fg=yellow,bold, or as SGR
// numbers. Every color names a palette slot, so the theme decides how it
// looks; hex is refused for that reason.
func TestParseStyle(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"1;38;5;0;48;5;12", "1;38;5;0;48;5;12"},
		{"fg=yellow,bold", "38;5;3;1"},
		{"fg=black bg=brightgreen bold", "38;5;0;48;5;10;1"},
		{"fg=colour208,underscore", "38;5;208;4"},
		{"fg=color8,italics,reverse", "38;5;8;3;7"},
		{"FG=Red, Dim", "38;5;1;2"},
		{"fg=default,bg=default", "39;49"},
		{"fg=bright-magenta", "38;5;13"},
	}
	for _, c := range cases {
		got, err := parseStyle(c.in)
		if err != nil || got != c.want {
			t.Errorf("parseStyle(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"fg=#ff0000", "fg=orange", "fg=colour256", "sparkle", "bg=", "38;5;x"} {
		if _, err := parseStyle(in); err == nil {
			t.Errorf("parseStyle(%q): want an error", in)
		}
	}
	if _, err := parseStyle("fg=#ff0000"); err == nil || !strings.Contains(err.Error(), "palette") {
		t.Errorf("hex: the error should say to use a palette color, got %v", err)
	}
}
