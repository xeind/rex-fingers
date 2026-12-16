package patterns

import (
	"slices"
	"testing"
)

func copies(t *testing.T, set *Set, line string) []string {
	t.Helper()
	var out []string
	for _, m := range set.Find(line) {
		out = append(out, line[m.CopyStart:m.CopyEnd])
	}
	return out
}

func TestBuiltinPatterns(t *testing.T) {
	set, err := Compile(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		line string
		want []string
	}{
		{"one /usr/local/bin/rex two", []string{"/usr/local/bin/rex"}},
		{"see ~/.config/rex/init.lua:12", []string{"~/.config/rex/init.lua:12"}},
		{"open https://example.com/x?y=1&z=2 now", []string{"https://example.com/x?y=1&z=2"}},
		{"clone git@github.com:xeind/rex-fingers.git", []string{"git@github.com:xeind/rex-fingers.git"}},
		// A Rex session link, from Copy Session Link, whole.
		{"open rex://session/abc123?window=w2 now", []string{"rex://session/abc123?window=w2"}},
		{"commit deadbeefcafe1234 by me", []string{"deadbeefcafe1234"}},
		{"id 3b241101-e2bb-4255-8caf-4136c566a962 ok", []string{"3b241101-e2bb-4255-8caf-4136c566a962"}},
		{"addr 0x7ffee3 and 10.0.0.42 port 8080", []string{"0x7ffee3", "10.0.0.42"}},
		{"\tmodified:   src/main.go", []string{"src/main.go"}},
		{"--- a/internal/ui/ui.go", []string{"internal/ui/ui.go"}},
		{"pod nginx-deployment-66b6c48dd5-7xb2r running", []string{"nginx-deployment-66b6c48dd5-7xb2r"}},
		{`cp "My Documents/notes.txt" '/tmp/a b/c'`, []string{"My Documents/notes.txt", "/tmp/a b/c"}},
		{"src/app.ts:10:5 - error: cannot find", []string{"src/app.ts:10:5"}},
		{"at 21:27:05 and ::1", []string{"::1"}},
		{"Pane::Annotate => tr(\"Annotate\"), std::abc, a::b", nil},
		{"Pane::HudAppearance => \"HUD appearance\",", nil},
		{"main.go:42: undefined: x", []string{"main.go:42"}},
		{"see [the docs](https://example.com/docs) first", []string{"https://example.com/docs"}},
		{"accent = #c6b18e and #FF9E3B", []string{"#c6b18e", "#FF9E3B"}},
		{"inet6 fe80::1c3a:ff:fe12:3456%en0 and 2001:db8::1", []string{"fe80::1c3a:ff:fe12:3456%en0", "2001:db8::1"}},
		{"Author: Xein <someone@example.com>", []string{"someone@example.com"}},
		{"go: added golang.org/x/term v0.47.0 and v2.1.318-beta.1", []string{"golang.org/x/term", "v0.47.0", "v2.1.318-beta.1"}},
		{"nothing here", nil},
		// sha needs a digit and must stand alone: hex letters inside a
		// word, or a word spelled only in a to f, are not hashes.
		{"draft a feedback text to local/codex-findings.md", []string{"local/codex-findings.md"}},
		{"words deadbeef defaced acceded effaced", nil},
		{"commit 3f2a9c1 then deadbee1: fix", []string{"3f2a9c1", "deadbee1"}},
		{"ref abcdef1234567890abcdef1234567890abcdef12 tag", []string{"abcdef1234567890abcdef1234567890abcdef12"}},
		// resume: the whole command that reopens a coding agent's
		// session, so a paste is ready to run. The forms are those the
		// agents print when they exit and that Rex records for them.
		{"claude --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"claude --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"Resume this session with: claude -r 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"claude -r 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"pi --session 0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", []string{"pi --session 0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}},
		{"pi --session ~/.pi/agent/sessions/x/2026-12-14.jsonl", []string{"pi --session ~/.pi/agent/sessions/x/2026-12-14.jsonl"}},
		{"To continue this session, run codex resume 0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", []string{"codex resume 0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}},
		{"opencode -s ses_3f2a9c8e1b7d", []string{"opencode -s ses_3f2a9c8e1b7d"}},
		{"opencode --session ses_3f2a9c8e1b7d", []string{"opencode --session ses_3f2a9c8e1b7d"}},
		// The other agents Rex's built-in resume rules know.
		{"copilot --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"copilot --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"crush --session 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"crush --session 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"gemini --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"gemini --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"vibe --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"vibe --resume 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		// agy, and opencode's Rust and Node builds, which report under
		// their own names.
		{"agy --conversation 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d", []string{"agy --conversation 1b2c3d4e-5f60-4a7b-8c9d-0e1f2a3b4c5d"}},
		{"opencode-native --session ses_3f2a9c8e1b7d", []string{"opencode-native --session ses_3f2a9c8e1b7d"}},
		{"opencode2-node --session ses_3f2a9c8e1b7d", []string{"opencode2-node --session ses_3f2a9c8e1b7d"}},
		// A picker with no session, a word after the flag, and a program
		// whose name only ends in pi are no resume command.
		{"type claude --resume to pick one", nil},
		{"mypi --session 0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", []string{"0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}},
	}
	for _, c := range cases {
		if got := copies(t, set, c.line); !slices.Equal(got, c.want) {
			t.Errorf("%q: want %q, got %q", c.line, c.want, got)
		}
	}
}

// digit is out of the default set and in by name, and matches carry the
// weight of their pattern.
func TestDefaultLeavesOutDigit(t *testing.T) {
	set, err := Compile(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := copies(t, set, "port 8080 open"); len(got) != 0 {
		t.Fatalf("digit matched by default: %v", got)
	}
	set, err = Compile([]string{"digit", "path"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ms := set.Find("port 8080 at /tmp/x")
	if len(ms) != 2 || ms[0].Weight != Weight["digit"] || ms[1].Weight != Weight["path"] {
		t.Fatalf("matches %+v", ms)
	}
}

// A pattern left out by name is off, and the others stay on.
func TestWithoutLeavesOutNamedPatterns(t *testing.T) {
	names, err := Without(Default(), []string{"resume", "uuid"})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(names, "resume") || slices.Contains(names, "uuid") || !slices.Contains(names, "path") {
		t.Fatalf("names %v", names)
	}
	if _, err := Without(Default(), []string{"resumes"}); err == nil {
		t.Error("an unknown name: want an error")
	}
}

func TestOverlapsKeepLeftmostLongest(t *testing.T) {
	set, _ := Compile(nil, nil)
	// The full hex token matches sha once, keeping the leftmost longest
	// match without splitting out a shorter hit inside it.
	got := copies(t, set, "cafe1234beef")
	if !slices.Equal(got, []string{"cafe1234beef"}) {
		t.Fatalf("got %q", got)
	}
}

func TestExtraPatternWithMatchGroup(t *testing.T) {
	set, err := Compile([]string{"url"}, []string{`Error: (?<match>.+)`})
	if err != nil {
		t.Fatal(err)
	}
	got := copies(t, set, "Error: disk full")
	if !slices.Equal(got, []string{"disk full"}) {
		t.Fatalf("got %q", got)
	}
	if _, err := Compile([]string{"nope"}, nil); err == nil {
		t.Fatal("unknown pattern name was accepted")
	}
}
