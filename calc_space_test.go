package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// SpaceNone summed inside calc() must be a <length>. A bare 0 is a <number>
// there, the whole calc() is invalid and the browser drops the declaration: a
// Docked(Viewport, EdgeTop, …, SpaceNone) + DockedClear(Space12) toast stack
// lost its inset-block-start and covered the app bar it was meant to clear.
func TestSpaceNoneInsideCalcIsALength(t *testing.T) {
	w := testWidget{name: "cx", kind: widget.Region}
	s := widgetstyle.For(w).
		Part("stack",
			widgetstyle.Docked(widgetstyle.Viewport, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone),
			widgetstyle.DockedClear(widgetstyle.Space12),
		).
		Part("host", widgetstyle.FloatingChrome(widgetstyle.EdgeBottom, widgetstyle.IconLg, widgetstyle.SpaceNone)).
		Part("list", widgetstyle.Scroll(), widgetstyle.ScrollGutter(widgetstyle.SpaceNone)).
		Stylesheet().String()

	for _, bad := range []string{"calc(0 +", "+ 0)", "+ 2 * 0)"} {
		if strings.Contains(s, bad) {
			t.Errorf("SpaceNone emitted a unitless 0 inside calc() (%q), got:\n%s", bad, s)
		}
	}
	if !strings.Contains(s, "inset-block-start: calc(0px + var(--space-12") {
		t.Errorf("expected DockedClear to add to a 0px gap, got:\n%s", s)
	}
}
