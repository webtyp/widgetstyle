package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// A small button (the grid tools under a floor plan) is Button + ControlBoxCompact: the compact height must win. Before,
// Button's control height was emitted after the compact one and the "small" buttons stayed 56px tall.
func TestButton_CompactHeightWins(t *testing.T) {
	w := testWidget{name: "map", kind: widget.Region}
	s := widgetstyle.For(w).Part("small", widgetstyle.Button(widgetstyle.Panel), widgetstyle.ControlBoxCompact()).Stylesheet().String()
	compact := "min-height: " + css.ControlHeightCompact.Var() + ";"
	full := "min-height: " + css.ControlHeight.Var() + ";"
	if !strings.Contains(s, compact) {
		t.Fatalf("want the compact height, got:\n%s", s)
	}
	if strings.Contains(s, full) {
		t.Fatalf("a compact button must not also carry the full control height, got:\n%s", s)
	}
}
