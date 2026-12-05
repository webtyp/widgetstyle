package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func TestAppBar_BaseAndReveal(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Menu}

	s := widgetstyle.For(w).
		Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase)).
		Stylesheet().
		String()

	for _, want := range []string{
		"display: flex;",
		"align-items: center;",
		"flex-shrink: 0;",
		"block-size: var(--space-12",
		"padding-inline: var(--space-3",
		"border-radius: 0;",
		"margin-block-start: calc(-1 * var(--space-12",
		"transition: margin-block-start var(--duration-base",
		"var(--ease-in-out",
		`.w[data-open="true"] {`,
		"margin-block-start: 0;",
		"@media (prefers-reduced-motion: reduce) {",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("expected AppBar output to contain %q, got:\n%s", want, s)
		}
	}
}

func TestAppBar_MotionNone(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Menu}

	s := widgetstyle.For(w).
		Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionNone)).
		Stylesheet().
		String()

	if strings.Contains(s, "transition: margin-block-start") {
		t.Errorf("MotionNone must not emit transition, got:\n%s", s)
	}
	if !strings.Contains(s, "margin-block-start: calc(-1 * var(--space-12") {
		t.Errorf("MotionNone still retracts by negative margin, got:\n%s", s)
	}
	if !strings.Contains(s, "margin-block-start: 0;") {
		t.Errorf("MotionNone still resets margin on reveal, got:\n%s", s)
	}
}

func TestAppBar_DevicePath(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Menu}

	s := widgetstyle.For(w).
		On(css.Mobile, widget.Part("bar"), widgetstyle.AppBar(widget.Open, widgetstyle.MotionFast)).
		Stylesheet().
		String()

	if !strings.Contains(s, "@media (max-width: 639.98px)") {
		t.Fatalf("expected mobile media query, got:\n%s", s)
	}
	if !strings.Contains(s, ".w__bar {") {
		t.Errorf("expected .w__bar in mobile media block, got:\n%s", s)
	}
	if !strings.Contains(s, `.w__bar[data-open="true"] {`) {
		t.Errorf("expected .w__bar[data-open=\"true\"] in mobile media block, got:\n%s", s)
	}
	if !strings.Contains(s, "margin-block-start: 0;") {
		t.Errorf("expected reveal margin in mobile media block, got:\n%s", s)
	}
}

func TestAppBar_ValidationForbiddenPairings(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Menu}

	// 1. With ControlBox
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic for AppBar + ControlBox")
			}
		}()
		widgetstyle.For(w).Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase), widgetstyle.ControlBox()).Stylesheet()
	}()

	// 2. With Docked
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic for AppBar + Docked")
			}
		}()
		widgetstyle.For(w).Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase), widgetstyle.Docked(widgetstyle.Viewport, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space3)).Stylesheet()
	}()

	// 3. With RevealedBy
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic for AppBar + RevealedBy")
			}
		}()
		widgetstyle.For(w).Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase), widgetstyle.RevealedBy(widget.Open)).Stylesheet()
	}()

	// 4. Disallowed state for widget kind
	// Region only allows SpanFull; Open is disallowed.
	wRegion := testWidget{name: "reg", kind: widget.Region}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic for disallowed AppBar state")
			}
		}()
		widgetstyle.For(wRegion).Root(widgetstyle.AppBar(widget.Open, widgetstyle.MotionBase)).Stylesheet()
	}()
}
