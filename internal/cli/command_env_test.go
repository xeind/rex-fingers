package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xeind/rex-fingers/internal/ui"
)

func TestCommandEnvAddsUTF8Locale(t *testing.T) {
	cases := []struct {
		name string
		env  []string
		add  bool
	}{
		{"empty, as under the Rex server", []string{"HOME=/x"}, true},
		{"LANG utf-8", []string{"LANG=en_US.UTF-8"}, false},
		{"LANG utf8 lowercase", []string{"LANG=C.utf8"}, false},
		{"LC_CTYPE utf-8", []string{"LC_CTYPE=de_DE.UTF-8"}, false},
		{"LC_ALL overrides a utf-8 LANG", []string{"LANG=en_US.UTF-8", "LC_ALL=C"}, true},
		{"LANG without encoding", []string{"LANG=C"}, true},
	}
	for _, c := range cases {
		got := commandEnv(c.env)
		added := len(got) == len(c.env)+1 && got[len(got)-1] == "LANG=en_US.UTF-8"
		if added != c.add {
			t.Errorf("%s: env %v, got %v", c.name, c.env, got)
		}
		if !c.add && strings.Join(got, "\x00") != strings.Join(c.env, "\x00") {
			t.Errorf("%s: env changed: %v", c.name, got)
		}
	}
}

// An action command runs under the Rex server's PATH, which on a Mac holds
// no rex. The directory of rex is added, so an action can call rex, such
// as rex split.
func TestActionCommandFindsRex(t *testing.T) {
	bin := t.TempDir()
	out := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(filepath.Join(bin, "rex"), []byte("#!/bin/sh\necho \"rex $*\" > \"$RF_OUT\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_BIN_DIR", bin)
	t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")
	t.Setenv("RF_OUT", out)
	sel := ui.Selection{Target: &ui.Target{Text: "claude --resume x"}}
	if err := runAction(`rex split -- sh -c "$(cat)"`, sel, "true", io.Discard, nil, func() string { return t.TempDir() }); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(out)
	if want := "rex split -- sh -c claude --resume x\n"; string(got) != want {
		t.Errorf("rex got %q, want %q", got, want)
	}
}
