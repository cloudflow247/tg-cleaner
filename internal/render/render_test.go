package render

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestColorEnabledForcedOff(t *testing.T) {
	r := Renderer{TTY: true, NoColor: true}
	if r.ColorEnabled() {
		t.Fatal("NoColor must disable color even on a TTY")
	}
	if !(Renderer{TTY: true}).ColorEnabled() {
		t.Fatal("a plain TTY should enable color")
	}
	if (Renderer{TTY: false}).ColorEnabled() {
		t.Fatal("a pipe should disable color")
	}
}

func TestTablePlainHasNoANSI(t *testing.T) {
	r := Renderer{TTY: false}
	out := r.Table([]string{"A", "B"}, [][]string{{"1", "2"}}, nil)
	if strings.Contains(out, "\x1b[") {
		t.Errorf("piped table must not contain ANSI escapes: %q", out)
	}
	if !strings.Contains(out, "1") || !strings.Contains(out, "2") {
		t.Errorf("table missing cell data: %q", out)
	}
}

func TestJSONRoundTrips(t *testing.T) {
	r := Renderer{}
	out, err := r.JSON(map[string]int{"n": 3})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]int
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not valid JSON: %v (%q)", err, out)
	}
	if got["n"] != 3 {
		t.Errorf("got %v", got)
	}
}
