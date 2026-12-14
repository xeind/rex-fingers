package rexcli

import "testing"

// A format reply is whole unless it has an id, which Rex sends as a
// number when more output remains to read with blob_read.
func TestWholeContent(t *testing.T) {
	cases := []struct {
		reply string
		want  string
		whole bool
	}{
		{`{"content":"screen"}`, "screen", true},
		{`{"content":""}`, "", true},
		{`{"content":"first part","id":7}`, "", false},
		{`{"content":"first part","id":7,"eof":false,"total":2000000}`, "", false},
		{`{}`, "", false},
		{`not json`, "", false},
	}
	for _, c := range cases {
		got, whole := wholeContent([]byte(c.reply))
		if got != c.want || whole != c.whole {
			t.Errorf("%s: got %q, %v; want %q, %v", c.reply, got, whole, c.want, c.whole)
		}
	}
}
