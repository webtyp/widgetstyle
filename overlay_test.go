package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type testWidget struct {
	name widget.Name
	kind widget.Kind
}

func (t testWidget) WidgetName() widget.Name { return t.name }
func (t testWidget) WidgetKind() widget.Kind { return t.kind }

func TestBackdrop(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Dialog}

	// 1. widgetstyle.For(w).Root(Backdrop(Viewport)) emits position: fixed and inset: 0 and z-index: var(--z-modal,300);
	s1 := widgetstyle.For(w).Root(widgetstyle.Backdrop(widgetstyle.Viewport)).Stylesheet().String()
	if !strings.Contains(s1, "position: fixed;") {
		t.Errorf("expected s1 to contain 'position: fixed;', got:\n%s", s1)
	}
	if !strings.Contains(s1, "inset: 0;") {
		t.Errorf("expected s1 to contain 'inset: 0;', got:\n%s", s1)
	}
	if !strings.Contains(s1, "z-index: var(--z-modal,300);") {
		t.Errorf("expected s1 to contain 'z-index: var(--z-modal,300);', got:\n%s", s1)
	}

	// 2. widgetstyle.For(w).Root(Backdrop(Parent)) emits position: absolute (no fixed)
	s2 := widgetstyle.For(w).Root(widgetstyle.Backdrop(widgetstyle.Parent)).Stylesheet().String()
	if !strings.Contains(s2, "position: absolute;") {
		t.Errorf("expected s2 to contain 'position: absolute;', got:\n%s", s2)
	}
	if strings.Contains(s2, "position: fixed;") {
		t.Errorf("expected s2 NOT to contain 'position: fixed;', got:\n%s", s2)
	}

	// 3. widgetstyle.For(w).Root(Veil(), Backdrop(Viewport)) emits a background-color with color-mix
	s4 := widgetstyle.For(w).Root(widgetstyle.Veil(), widgetstyle.Backdrop(widgetstyle.Viewport)).Stylesheet().String()
	if !strings.Contains(s4, "background-color:") {
		t.Errorf("expected s4 to contain 'background-color:', got:\n%s", s4)
	}
	if !strings.Contains(s4, "color-mix(") {
		t.Errorf("expected s4 to contain 'color-mix(', got:\n%s", s4)
	}
	// Not var(--color-surface: the color-mix() argument is
	// css.ColorSurface.NestedEnhanced(), a literal light-dark(...) with no
	// var() anywhere — a var() here, even to an always-safe property, would
	// defer this whole declaration's validity to computed-value time and
	// break the legacy-Safari fallback (see css.Token.NestedEnhanced).
	if !strings.Contains(s4, "light-dark(") {
		t.Errorf("expected s4 to contain 'light-dark(', got:\n%s", s4)
	}

	// 4. RevealedBy case
	s5 := widgetstyle.For(w).
		Part(widget.Part("p"), widgetstyle.Backdrop(widgetstyle.Viewport), widgetstyle.RevealedBy(widget.Open)).
		Stylesheet().
		String()

	idxWidgets := strings.Index(s5, "@layer widgets {")
	idxStates := strings.Index(s5, "@layer states {")
	if idxWidgets == -1 {
		t.Error("expected to find @layer widgets")
	}
	if idxStates == -1 {
		t.Error("expected to find @layer states")
	}
	if idxWidgets >= idxStates {
		t.Errorf("expected @layer widgets to come before @layer states in:\n%s", s5)
	}

	widgetsPart := s5[idxWidgets:idxStates]
	statesPart := s5[idxStates:]

	if !strings.Contains(widgetsPart, ".w__p {") || !strings.Contains(widgetsPart, "display: none;") {
		t.Errorf("expected .w__p with display: none; in @layer widgets part, got:\n%s", widgetsPart)
	}

	if !strings.Contains(statesPart, ".w__p[data-open=\"true\"] {") || !strings.Contains(statesPart, "display: block;") {
		t.Errorf("expected .w__p[data-open=\"true\"] with display: block; in @layer states part, got:\n%s", statesPart)
	}
}

// EdgeStrip spans the full block axis of its Scope plus one inline edge, and
// — the property that differentiates it from Drawer() — never forces a
// width. It also carries no RevealedBy() requirement: unlike Drawer, it is
// permanent chrome, not a toggled panel.
func TestEdgeStripSpansFullEdgeWithNoForcedWidth(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	sheet := widgetstyle.For(w).
		Part("next", widgetstyle.EdgeStrip(widgetstyle.Parent, widgetstyle.SideEnd))

	if errs := sheet.Validate(); len(errs) > 0 {
		t.Fatalf("EdgeStrip alone (no RevealedBy) must validate, got: %v", errs)
	}

	out := sheet.Stylesheet().String()
	if !strings.Contains(out, "position: absolute;") {
		t.Errorf("expected Parent-scoped EdgeStrip to emit position: absolute;, got:\n%s", out)
	}
	if !strings.Contains(out, "inset-block: 0;") {
		t.Errorf("expected inset-block: 0;, got:\n%s", out)
	}
	if !strings.Contains(out, "inset-inline-end: 0;") {
		t.Errorf("expected EdgeStrip(SideEnd) to emit inset-inline-end: 0;, got:\n%s", out)
	}
	if strings.Contains(out, "inset-inline-start:") {
		t.Errorf("expected exactly one inline inset, not both, got:\n%s", out)
	}
	if strings.Contains(out, "width:") {
		t.Errorf("EdgeStrip must never force a width — that is what differentiates it from Drawer(), got:\n%s", out)
	}
}

// Viewport-scoped EdgeStrip is position: fixed and claims the widget's own
// stacking layer, the same split Docked/Backdrop already draw between local
// chrome and a real overlay.
func TestEdgeStripViewportScopeIsFixed(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.EdgeStrip(widgetstyle.Viewport, widgetstyle.SideStart)).Stylesheet().String()

	if !strings.Contains(s, "position: fixed;") {
		t.Errorf("expected Viewport-scoped EdgeStrip to emit position: fixed;, got:\n%s", s)
	}
	if !strings.Contains(s, "inset-inline-start: 0;") {
		t.Errorf("expected EdgeStrip(SideStart) to emit inset-inline-start: 0;, got:\n%s", s)
	}
}

// TestRevealedByWinsOverCenterContent: a part with BOTH RevealedBy and
// CenterContent must end hidden — CenterContent opens a block with
// display: flex, and a flex declaration emitted AFTER the reveal's
// display: none would resurrect a part that is supposed to stay parked
// until its state arrives. The last display: wins in CSS, so the hiding
// declaration has to be the very last one in the @layer widgets block.
// Regression: the reveal block used to sit before CenterContent, and the
// platform's hamburger (RevealedBy + CenterContent) never hid on scroll.
func TestRevealedByWinsOverCenterContent(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).
		Part(widget.Part("p"), widgetstyle.RevealedBy(widget.Open), widgetstyle.CenterContent()).
		Stylesheet().
		String()

	// The .w__p rule lives in @layer widgets; the reveal state lives in
	// @layer states. The LAST display declaration inside the widgets block
	// decides what the part looks like while parked.
	idxWidgets := strings.Index(s, "@layer widgets {")
	idxStates := strings.Index(s, "@layer states {")
	if idxWidgets == -1 || idxStates == -1 {
		t.Fatalf("expected @layer widgets and @layer states, got:\n%s", s)
	}
	widgetsPart := s[idxWidgets:idxStates]

	if !strings.Contains(widgetsPart, ".w__p {") {
		t.Fatalf("expected .w__p in @layer widgets part, got:\n%s", widgetsPart)
	}
	ruleBlock := widgetsPart[strings.Index(widgetsPart, ".w__p {"):]
	if !strings.Contains(ruleBlock, "display: none;") {
		t.Errorf("expected .w__p to carry display: none; while parked, got:\n%s", ruleBlock)
	}
	if !strings.Contains(ruleBlock, "display: flex;") {
		t.Errorf("expected .w__p to carry CenterContent's display: flex, got:\n%s", ruleBlock)
	}
	// display: none must come AFTER display: flex inside the block.
	flexIdx := strings.Index(ruleBlock, "display: flex;")
	noneIdx := strings.Index(ruleBlock, "display: none;")
	if noneIdx < flexIdx {
		t.Errorf("expected display: none; to come AFTER display: flex;, got:\n%s", ruleBlock)
	}
}

func TestInputBox(t *testing.T) {
	w := testWidget{name: "ib", kind: widget.Form}
	s := widgetstyle.For(w).
		Part("field", widgetstyle.InputBox()).
		Stylesheet().String()

	for _, want := range []string{
		"min-height: var(--control-height",
		"border-radius: var(--radius-md",
		"border: 1px solid var(--color-outline",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("InputBox() missing %q, got:\n%s", want, s)
		}
	}
}

func TestDeviceVeilRequiresBackdrop(t *testing.T) {
	w := testWidget{name: "dv", kind: widget.Combobox}
	// Valid: Backdrop on base Part, Veil only on Mobile.
	valid := widgetstyle.For(w).
		Part("backdrop", widgetstyle.Backdrop(widgetstyle.Viewport)).
		On(css.Mobile, "backdrop", widgetstyle.Veil())
	if errs := valid.Validate(); len(errs) != 0 {
		t.Fatalf("expected valid sheet, got errs: %v", errs)
	}
	out := valid.Stylesheet().String()
	if !strings.Contains(out, "@media "+css.Mobile.Query()) || !strings.Contains(out, "backdrop-filter: blur(") {
		t.Errorf("expected mobile @media Veil(), got:\n%s", out)
	}

	// Invalid: Veil on Mobile without Backdrop anywhere on that part.
	invalid := widgetstyle.For(w).
		Part("panel", widgetstyle.As(widgetstyle.Panel)).
		On(css.Mobile, "panel", widgetstyle.Veil())
	if errs := invalid.Validate(); len(errs) == 0 {
		t.Errorf("expected validation error for On(Mobile, Veil()) without Backdrop()")
	}
}

// SharpVeil is the wash without the blur: the page behind a popover sheet stays sharp so the control it came from is still
// recognisable, while Veil (a dialog that takes over) keeps softening it.
func TestSharpVeilWashesWithoutBlurAndVeilStillBlurs(t *testing.T) {
	w := testWidget{name: "pop", kind: widget.Dialog}
	scrim := widgetstyle.For(w).Part("wash", widgetstyle.Backdrop(widgetstyle.Viewport), widgetstyle.SharpVeil()).Stylesheet().String()
	if !strings.Contains(scrim, "color-mix(") {
		t.Errorf("SharpVeil must paint the wash, got:\n%s", scrim)
	}
	if strings.Contains(scrim, "backdrop-filter") {
		t.Errorf("SharpVeil must never blur what is behind, got:\n%s", scrim)
	}
	veil := widgetstyle.For(w).Part("wash", widgetstyle.Backdrop(widgetstyle.Viewport), widgetstyle.Veil()).Stylesheet().String()
	if !strings.Contains(veil, "backdrop-filter: blur(") {
		t.Errorf("Veil keeps its blur, got:\n%s", veil)
	}
}

func TestSharpVeilWithoutBackdropIsRejected(t *testing.T) {
	w := testWidget{name: "pop", kind: widget.Dialog}
	if err := widgetstyle.For(w).Part("wash", widgetstyle.SharpVeil()).Validate(); err == nil {
		t.Error("SharpVeil without Backdrop must be rejected like Veil")
	}
}

// BottomSheet rests on the bottom edge, full width, parked below the screen until revealed.
func TestBottomSheetRestsOnTheBlockEndEdge(t *testing.T) {
	w := testWidget{name: "pop", kind: widget.Dialog}
	s := widgetstyle.For(w).
		Part("sheet", widgetstyle.BottomSheet(widgetstyle.MotionBase), widgetstyle.RevealedBy(widget.Open)).
		Stylesheet().String()
	for _, want := range []string{"position: fixed;", "inset-block-end: 0;", "inset-inline: 0;", "width: 100%;", "translateY(100%)"} {
		if !strings.Contains(s, want) {
			t.Errorf("BottomSheet must emit %q, got:\n%s", want, s)
		}
	}
	if strings.Contains(s, "inset-block: 0;") {
		t.Errorf("BottomSheet is not full height, got:\n%s", s)
	}
}

// Overlap makes the flyout cover its anchor instead of hanging under it; without a Flyout there is nothing to overlap.
func TestOverlapStartsTheFlyoutAtTheTopOfItsAnchor(t *testing.T) {
	w := testWidget{name: "pop", kind: widget.Disclosure}
	under := widgetstyle.For(w).Part("panel", widgetstyle.Flyout(widgetstyle.SideStart)).Stylesheet().String()
	if !strings.Contains(under, "inset-block-start: 100%;") {
		t.Errorf("a flyout hangs under its anchor by default, got:\n%s", under)
	}
	over := widgetstyle.For(w).Part("panel", widgetstyle.Flyout(widgetstyle.SideStart), widgetstyle.Overlap()).Stylesheet().String()
	if !strings.Contains(over, "inset-block-start: 0;") || strings.Contains(over, "inset-block-start: 100%;") {
		t.Errorf("Overlap must start the flyout at the top of its anchor, got:\n%s", over)
	}
	if err := widgetstyle.For(w).Part("panel", widgetstyle.Overlap()).Validate(); err == nil {
		t.Error("Overlap without Flyout must be rejected")
	}
}
