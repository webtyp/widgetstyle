package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func TestAppearOnScrollIsDrivenByTheViewAndShipsItsKeyframesOnce(t *testing.T) {
	w := testWidget{name: "landing", kind: widget.Region}
	out := widgetstyle.For(w).
		Part(widget.Part("card"), widgetstyle.AppearOnScroll()).
		Part(widget.Part("title"), widgetstyle.AppearOnScroll()).
		Stylesheet().String()

	if !strings.Contains(out, "animation-timeline: view();") {
		t.Fatalf("AppearOnScroll must be scroll-driven (view timeline), got:\n%s", out)
	}
	if n := strings.Count(out, "@keyframes tw-appear"); n != 1 {
		t.Fatalf("tw-appear keyframes must be emitted exactly once, got %d", n)
	}
}

// The arrival animates `translate`, never `transform`: with `fill: both` a
// transform keyframe would freeze the card and kill its Lift() hover cue.
func TestAppearOnScrollLeavesTransformFreeForHoverLift(t *testing.T) {
	w := testWidget{name: "card", kind: widget.Region}
	out := widgetstyle.For(w).
		Root(widgetstyle.AppearOnScroll(), widgetstyle.SurfaceMotion()).
		Cue(widget.Hover, "", widgetstyle.Lift()).
		Stylesheet().String()

	kf := out[strings.Index(out, "@keyframes tw-appear"):]
	kf = kf[:strings.Index(kf, "}\n}")]
	if strings.Contains(kf, "transform") {
		t.Fatalf("tw-appear must not animate transform, got:\n%s", kf)
	}
}

func TestParallaxOnScrollDriftsOnlyWhileLeaving(t *testing.T) {
	w := testWidget{name: "hero", kind: widget.Region}
	out := widgetstyle.For(w).
		Part(widget.Part("media"), widgetstyle.ParallaxOnScroll()).
		Stylesheet().String()

	if !strings.Contains(out, "animation-range: exit 0% exit 100%;") || !strings.Contains(out, "@keyframes tw-parallax") {
		t.Fatalf("ParallaxOnScroll must run in the exit range with its keyframes, got:\n%s", out)
	}
	if !strings.Contains(out, ":has(> .hero__media)") || !strings.Contains(out, "view-timeline: --tw-parallax;") {
		t.Fatalf("the clipping parent must publish the parallax view timeline, got:\n%s", out)
	}
	if strings.Contains(out, "tw-appear") {
		t.Fatalf("unused tw-appear keyframes must not be emitted, got:\n%s", out)
	}
}

func TestScrollMotionStopsUnderReducedMotion(t *testing.T) {
	w := testWidget{name: "landing", kind: widget.Region}
	out := widgetstyle.For(w).
		Part(widget.Part("card"), widgetstyle.AppearOnScroll()).
		Part(widget.Part("media"), widgetstyle.ParallaxOnScroll()).
		Stylesheet().String()

	rm := out[strings.Index(out, "prefers-reduced-motion"):]
	for _, sel := range []string{".landing__card", ".landing__media"} {
		if !strings.Contains(rm, sel) {
			t.Errorf("%s must be silenced under prefers-reduced-motion, got:\n%s", sel, rm)
		}
	}
	if !strings.Contains(rm, "animation: none") {
		t.Errorf("reduced motion must stop the scroll animations, got:\n%s", rm)
	}
}

func TestStickyGlassPinsOverABlurredTranslucentSurface(t *testing.T) {
	w := testWidget{name: "nav", kind: widget.Region}
	out := widgetstyle.For(w).Root(widgetstyle.StickyGlass()).Stylesheet().String()

	for _, want := range []string{"position: sticky;", "var(--z-sticky", "backdrop-filter: blur(var(--veil-blur", "color-mix("} {
		if !strings.Contains(out, want) {
			t.Errorf("StickyGlass missing %q, got:\n%s", want, out)
		}
	}
}

func TestStickyGlassRejectsASecondBackgroundOrPosition(t *testing.T) {
	w := testWidget{name: "nav", kind: widget.Region}
	cases := map[string]*widgetstyle.Sheet{
		"As":       widgetstyle.For(w).Root(widgetstyle.StickyGlass(), widgetstyle.As(widgetstyle.Page)),
		"Backdrop": widgetstyle.For(w).Root(widgetstyle.StickyGlass(), widgetstyle.Backdrop(widgetstyle.Parent)),
	}
	for name, sheet := range cases {
		if errs := sheet.Validate(); len(errs) == 0 {
			t.Errorf("StickyGlass + %s must be rejected", name)
		}
	}
}

func TestAppearOnScrollRejectsASecondAnimation(t *testing.T) {
	w := testWidget{name: "dot", kind: widget.Region}
	if errs := widgetstyle.For(w).Root(widgetstyle.AppearOnScroll(), widgetstyle.Pulse()).Validate(); len(errs) == 0 {
		t.Fatal("AppearOnScroll + Pulse must be rejected: both set animation")
	}
}
