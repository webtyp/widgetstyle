package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// TestChildrenJoinParent_DrawsNoBox: the part's children lay out in the parent's grid, so the part itself must be
// display: contents — and nothing that would hide it.
func TestChildrenJoinParent_DrawsNoBox(t *testing.T) {
	wd := &testWidget{name: "w", kind: widget.Region}
	s := widgetstyle.For(wd).Root(widgetstyle.ChildrenJoinParent()).Stylesheet().String()
	if !strings.Contains(s, "display: contents;") {
		t.Errorf("ChildrenJoinParent must emit display: contents:\n%s", s)
	}
	if strings.Contains(s, "display: none;") {
		t.Errorf("ChildrenJoinParent never hides the part:\n%s", s)
	}
}
