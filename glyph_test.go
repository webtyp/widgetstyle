package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// Glyph(Subtle) and Glyph(Inactive) are muted TEXT. Subtle's family base is the neutral surface (a background
// colour, for its hover states), so taking the glyph from the family base painted a RUT in the surface grey on a
// white sheet: invisible until hover. Inactive had no family base at all and emitted an empty colour.
func TestGlyph_MutedSurfacesPaintMutedText(t *testing.T) {
	for _, s := range []widgetstyle.Surface{widgetstyle.Subtle, widgetstyle.Inactive} {
		w := testWidget{name: "g", kind: widget.Region}
		got := widgetstyle.For(w).Part("sub", widgetstyle.Glyph(s)).Stylesheet().String()
		if !strings.Contains(got, "color: "+css.ColorMuted.EnhancedVar()+";") {
			t.Errorf("Glyph(%v): want muted text colour, got:\n%s", s, got)
		}
		if strings.Contains(got, "color: "+css.ColorSurface.EnhancedVar()+";") || strings.Contains(got, "color: ;") {
			t.Errorf("Glyph(%v): text painted with a background colour or nothing:\n%s", s, got)
		}
	}
}

func TestGlyph_AccentInversePaintsOnPrimary(t *testing.T) {
	for _, s := range []widgetstyle.Surface{widgetstyle.AccentInverse, widgetstyle.AccentHover} {
		w := testWidget{name: "g", kind: widget.Region}
		got := widgetstyle.For(w).Part("icon", widgetstyle.Glyph(s)).Stylesheet().String()
		if !strings.Contains(got, "color: "+css.ColorOnPrimary.EnhancedVar()+";") {
			t.Errorf("Glyph(%v): want on-primary ink colour, got:\n%s", s, got)
		}
	}
}

// A surface emits -webkit-text-fill-color, which beats color and is inherited: a red holiday (Glyph(Danger)) inside
// the calendar's month sheet came out in the sheet's ink. Glyph must paint the fill too, or it loses to any surface above it.
func TestGlyph_PaintsTheFillThatASurfaceAboveWouldInherit(t *testing.T) {
	w := testWidget{name: "g", kind: widget.Region}
	got := widgetstyle.For(w).Part("day", widgetstyle.Glyph(widgetstyle.Danger)).Stylesheet().String()
	want := "-webkit-text-fill-color: " + css.ColorDanger.EnhancedVar() + ";"
	if !strings.Contains(got, want) {
		t.Errorf("Glyph(Danger): want %q so it wins over an inherited surface fill, got:\n%s", want, got)
	}
}
