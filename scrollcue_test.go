package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// Every scroll region fades the edge where content is still hidden: no list can forget it, because there is no
// second way to scroll (the owner's rule: one form, in one place, everywhere).
func TestScroll_AlwaysFadesTheEdgeWithHiddenContentAndShipsTheAnimationOnce(t *testing.T) {
	w := testWidget{name: "rail", kind: widget.Region}

	s := widgetstyle.For(w).
		Part("a", widgetstyle.Scroll()).
		Part("b", widgetstyle.Scroll(), widgetstyle.ScrollGutter(widgetstyle.Space2)).
		Stylesheet().String()

	for _, want := range []string{"mask-image: linear-gradient(", "animation-timeline: scroll(self);", "@keyframes tw-scroll-cue", "@property --scroll-cue-start", "@property --scroll-cue-end"} {
		if !strings.Contains(s, want) {
			t.Errorf("expected %q in:\n%s", want, s)
		}
	}
	if n := strings.Count(s, "@keyframes tw-scroll-cue"); n != 1 {
		t.Errorf("the keyframes are shared, want 1 definition, got %d", n)
	}
	if !strings.Contains(s, ".rail__b") || strings.Count(s, "-webkit-mask-image: linear-gradient(") != 1 {
		t.Errorf("both regions, with and without gutter, share one fade rule, got:\n%s", s)
	}

	still := widgetstyle.For(w).Part("a", widgetstyle.Stack(widgetstyle.Space2)).Stylesheet().String()
	if strings.Contains(still, "scroll-cue") || strings.Contains(still, "mask-image") {
		t.Errorf("a part that does not scroll has no fade, got:\n%s", still)
	}
}
