package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// A section reached from the menu of a page with a sticky band landed with its title under that band: the jump
// put the section's top edge at the top of the scrollport, exactly where the band is painted.
func TestScrollClearLandsJumpTargetsBelowAStickyBand(t *testing.T) {
	w := testWidget{name: "landing", kind: widget.Region}
	out := widgetstyle.For(w).
		Part(widget.Part("section"), widgetstyle.ScrollClear(widgetstyle.Space12)).
		Stylesheet().String()

	if !strings.Contains(out, "scroll-margin-top: var(--space-12") {
		t.Fatalf("ScrollClear must keep the target that far below the top when scrolled to, got:\n%s", out)
	}
	tall := widgetstyle.For(w).
		Part(widget.Part("section"), widgetstyle.ScrollClear(widgetstyle.Space12, widgetstyle.Space4)).
		Stylesheet().String()
	if !strings.Contains(tall, "scroll-margin-top: calc(var(--space-12") || !strings.Contains(tall, " + var(--space-4") {
		t.Fatalf("a band taller than one step is cleared by the sum of the steps, got:\n%s", tall)
	}
}

// Following a menu link jumped instantly to the section: the reader lost where they were on the page.
func TestSmoothScrollGlidesToJumpTargetsUnlessMotionIsReduced(t *testing.T) {
	w := testWidget{name: "landing", kind: widget.Region}
	out := widgetstyle.For(w).Root(widgetstyle.SmoothScroll()).Stylesheet().String()

	at := strings.Index(out, "@media (prefers-reduced-motion: no-preference)")
	if at < 0 {
		t.Fatalf("SmoothScroll must only apply when the reader has not asked for reduced motion, got:\n%s", out)
	}
	block := out[at:]
	if !strings.Contains(block, ":root:has(.landing)") || !strings.Contains(block, "scroll-behavior: smooth;") {
		t.Fatalf("SmoothScroll must make the page's own scroller glide while the widget is on it, got:\n%s", out)
	}
}

// The arrival of a block ran linearly with the scroll and started from its full size: it read as a mechanical
// slide. It eases out and grows from slightly smaller, still animating only translate/scale/opacity.
func TestAppearOnScrollEasesOutAndZoomsIn(t *testing.T) {
	w := testWidget{name: "landing", kind: widget.Region}
	out := widgetstyle.For(w).Part(widget.Part("card"), widgetstyle.AppearOnScroll()).Stylesheet().String()

	if strings.Contains(out, "tw-appear linear") {
		t.Fatalf("AppearOnScroll must ease, not run linearly, got:\n%s", out)
	}
	kf := out[strings.Index(out, "@keyframes tw-appear"):]
	kf = kf[:strings.Index(kf, "}\n}")]
	if !strings.Contains(kf, "scale:") {
		t.Fatalf("AppearOnScroll must grow into place, got:\n%s", kf)
	}
}

// Each hero photo held still for its whole turn: the banner looked like a slideshow of stills. Every layer zooms
// slowly while it shows (scale, never transform) and starts again from its own size on its next turn.
func TestAutoRotateZoomsEachPhotoSlowlyWhileItShows(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}
	out := widgetstyle.For(w).Part("x", widgetstyle.AutoRotate()).Stylesheet().String()

	kf := out[strings.Index(out, "@keyframes tw-auto-rotate"):]
	kf = kf[:strings.Index(kf, "}\n}")]
	for _, want := range []string{"0% { opacity: 1; scale: 1;", "20% { opacity: 0; scale: 1.1;", "100% { opacity: 0; scale: 1;"} {
		if !strings.Contains(kf, want) {
			t.Errorf("AutoRotate keyframes must contain %q, got:\n%s", want, kf)
		}
	}
	if strings.Contains(kf, "transform") {
		t.Fatalf("the zoom must use scale, never transform, got:\n%s", kf)
	}
}

// On a phone the header's brand kept its full one-line width, so the menu button wrapped to a second row and the
// sticky bar grew three times taller. GiveWay lets the part yield its width first (its text wraps); SpanFull puts a
// part on a line of its own in a wrapping row as it already did across a grid.
func TestGiveWayYieldsWidthBeforeSiblingsWrap(t *testing.T) {
	w := testWidget{name: "bar", kind: widget.Region}
	out := widgetstyle.For(w).
		Part(widget.Part("brand"), widgetstyle.GiveWay()).
		Part(widget.Part("menu"), widgetstyle.SpanFull()).
		Stylesheet().String()

	if !strings.Contains(out, "flex: 1 1 0;") || !strings.Contains(out, "min-width: 0;") {
		t.Fatalf("GiveWay must start from no width and grow, got:\n%s", out)
	}
	if !strings.Contains(out, "flex-basis: 100%;") || !strings.Contains(out, "grid-column: 1 / -1;") {
		t.Fatalf("SpanFull must take the whole line in a wrapping row and in a grid, got:\n%s", out)
	}
}
