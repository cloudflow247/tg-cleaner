package theme

import (
	"strings"
	"testing"
)

func TestNewStylesRenderText(t *testing.T) {
	cases := map[string]string{
		"PaneTitle":   PaneTitle.Render("Dialogs"),
		"Footer":      Footer.Render("hint"),
		"HelpKey":     HelpKey.Render("q"),
		"HelpDesc":    HelpDesc.Render("quit"),
		"ScrollThumb": ScrollThumb.Render("█"),
		"ScrollTrack": ScrollTrack.Render("│"),
	}
	for name, out := range cases {
		if strings.TrimSpace(out) == "" {
			t.Errorf("%s rendered empty", name)
		}
	}
	if Pane.GetBorderStyle().Top == "" {
		t.Error("Pane must have a border")
	}
}
