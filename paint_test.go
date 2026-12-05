package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// An SVG shape ignores background-color and border: Paint must reach it through
// fill and stroke, from the same tokens As() gives a box.
func TestPaintFillsAndStrokesFromTheSurface(t *testing.T) {
	w := testWidget{name: "d", kind: widget.Region}
	s := widgetstyle.For(w).Part("box", widgetstyle.Paint(widgetstyle.Panel)).Stylesheet().String()

	for _, want := range []string{"fill: " + css.ColorSurface.EnhancedVar() + ";", "stroke: " + css.ColorOutline.EnhancedVar() + ";"} {
		if !strings.Contains(s, want) {
			t.Errorf("Paint(Panel) lacks %q, got:\n%s", want, s)
		}
	}
	if strings.Contains(s, "background-color") {
		t.Errorf("Paint must not set a background an SVG shape ignores, got:\n%s", s)
	}
}

// SVG text is filled, not coloured: Ink gives it the surface's text colour.
func TestInkFillsTextWithTheSurfaceTextColour(t *testing.T) {
	w := testWidget{name: "d", kind: widget.Region}
	s := widgetstyle.For(w).Part("name", widgetstyle.Ink(widgetstyle.Panel)).Stylesheet().String()

	if !strings.Contains(s, "fill: "+css.ColorOnSurface.EnhancedVar()+";") {
		t.Errorf("Ink(Panel) must fill with the on-surface colour, got:\n%s", s)
	}
}

// A line is a stroke with nothing filled: a curved path filled would paint the
// area under the curve. A solid role (Danger) has no border, so its line takes
// the role's own colour.
func TestLineStrokesWithoutFilling(t *testing.T) {
	w := testWidget{name: "d", kind: widget.Region}
	s := widgetstyle.For(w).
		Part("edge", widgetstyle.Line(widgetstyle.Panel), widgetstyle.Dashed()).
		Part("edge-error", widgetstyle.Line(widgetstyle.Danger)).
		Stylesheet().String()

	for _, want := range []string{"fill: none;", "stroke: " + css.ColorOutline.EnhancedVar() + ";", "stroke: " + css.ColorDanger.EnhancedVar() + ";", "stroke-dasharray:"} {
		if !strings.Contains(s, want) {
			t.Errorf("Line lacks %q, got:\n%s", want, s)
		}
	}
}

func TestPaintInkAndLineAreExclusive(t *testing.T) {
	w := testWidget{name: "d", kind: widget.Region}
	cases := map[string]*widgetstyle.Sheet{
		"Paint+Ink":    widgetstyle.For(w).Part("x", widgetstyle.Paint(widgetstyle.Panel), widgetstyle.Ink(widgetstyle.Panel)),
		"Paint+Line":   widgetstyle.For(w).Part("x", widgetstyle.Paint(widgetstyle.Panel), widgetstyle.Line(widgetstyle.Panel)),
		"Dashed alone": widgetstyle.For(w).Part("x", widgetstyle.Dashed()),
	}
	for name, s := range cases {
		if errs := s.Validate(); len(errs) == 0 {
			t.Errorf("%s must fail Validate()", name)
		}
	}
}

// A document with no body to inherit from (a standalone SVG) takes the theme's
// typeface from its root, or the viewer falls back to its own serif default.
func TestTypefaceSetsTheThemeFont(t *testing.T) {
	w := testWidget{name: "d", kind: widget.Region}
	s := widgetstyle.For(w).Root(widgetstyle.Typeface()).Stylesheet().String()
	if !strings.Contains(s, "font-family: "+css.FontSans.Var()+";") {
		t.Errorf("Typeface must set the theme font, got:\n%s", s)
	}
}
