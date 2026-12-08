package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// FixedGrid's column count never reflows, unlike Grid()'s auto-fit/minmax —
// it always reads --cols, which the rule declares as a value (never a
// literal repeat(N, 1fr)) so a stylesheet builder can set a sane default on
// a zero-value receiver and the host overrides the count per instance.
func TestFixedGridEmitsColsVariable(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.FixedGrid(3, widgetstyle.SpaceNone)).Stylesheet().String()

	if !strings.Contains(s, "--cols: 3;") {
		t.Errorf("expected --cols: 3; to be declared, got:\n%s", s)
	}
	if !strings.Contains(s, "grid-template-columns: repeat(var(--cols), minmax(0, 1fr));") {
		t.Errorf("expected the fixed-column track function reading var(--cols), got:\n%s", s)
	}
	if !strings.Contains(s, "display: grid;") {
		t.Errorf("expected display: grid;, got:\n%s", s)
	}
}

// The minmax(0, ...) floor is what stops a fixed column from blowing out its
// row on a narrow viewport — a bare 1fr track has no minimum and lets long
// unbreakable content (a date, a number) push the column past its share.
func TestFixedGridTrackHasZeroFloor(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.FixedGrid(7, widgetstyle.Space1)).Stylesheet().String()

	if strings.Contains(s, "repeat(var(--cols), 1fr)") {
		t.Errorf("FixedGrid's track must be minmax(0, 1fr), not a bare 1fr, got:\n%s", s)
	}
}

// A flow type used only inside On()/OnlyOn() has nothing to group with on
// the main emission path and is emitted from the device-scoped switch
// instead — a primitive missing from that switch is silently dropped
// (emit.go's own warning comment). This is the regression test for that
// failure mode, for FixedGrid specifically.
func TestFixedGridSurvivesDeviceScope(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).
		Part("strip", widgetstyle.Stack(widgetstyle.Space2)).
		On(css.Mobile, "strip", widgetstyle.FixedGrid(1, widgetstyle.SpaceNone)).
		Stylesheet().String()

	if !strings.Contains(s, "@media (max-width: 639.98px)") {
		t.Fatalf("expected a device-scoped block, got:\n%s", s)
	}
	mobileBlock := s[strings.Index(s, "@media (max-width: 639.98px)"):]
	if !strings.Contains(mobileBlock, "grid-template-columns: repeat(var(--cols), minmax(0, 1fr));") {
		t.Errorf("FixedGrid used inside On() must still emit its track function, got:\n%s", mobileBlock)
	}
	if !strings.Contains(mobileBlock, "--cols: 1;") {
		t.Errorf("FixedGrid used inside On() must still declare --cols, got:\n%s", mobileBlock)
	}
}

// ScrollRow must carry scroll-behavior:smooth so a same-page anchor link
// into one of its children slides instead of jumping — the mechanism a
// JS-free single-card carousel (prev/next as <a href="#childID">) depends on.
func TestScrollRowIsSmooth(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.ScrollRow(widgetstyle.Space2)).Stylesheet().String()

	if !strings.Contains(s, "scroll-behavior: smooth;") {
		t.Errorf("expected ScrollRow to emit scroll-behavior: smooth;, got:\n%s", s)
	}
}

func TestSpanFullEmitsGridColumn(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).
		Part("item", widgetstyle.SpanFull()).
		Stylesheet().String()

	if !strings.Contains(s, "grid-column: 1 / -1;") {
		t.Errorf("expected SpanFull to emit grid-column: 1 / -1;, got:\n%s", s)
	}
}

// Grid reflows by its CONTAINER's width (auto-fit), never past maxCols: a
// form in a narrow login card gets one column on any screen, the same form in
// a wide stage gets two and never three.
func TestGridCapsColumnsAndReflowsByContainer(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space2)).Stylesheet().String()

	if !strings.Contains(s, "--cols: 2;") {
		t.Errorf("expected --cols: 2; to be declared, got:\n%s", s)
	}
	const track = "grid-template-columns: repeat(auto-fit, minmax(max(min(var(--track), 100%), calc((100% - (var(--cols) - 1) * var(--gap)) / var(--cols))), 1fr));"
	if !strings.Contains(s, track) {
		t.Errorf("expected the capped auto-fit track, got:\n%s", s)
	}
}

func TestGridCapSurvivesDeviceScope(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).
		Part("strip", widgetstyle.Stack(widgetstyle.Space2)).
		On(css.Desktop, "strip", widgetstyle.Grid(3, widgetstyle.ColumnNarrow, widgetstyle.Space2)).
		Stylesheet().String()

	if !strings.Contains(s, "--cols: 3;") {
		t.Errorf("expected --cols: 3; inside the device scope, got:\n%s", s)
	}
}

func TestGridWithoutColumnsFailsValidate(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	errs := widgetstyle.For(w).Root(widgetstyle.Grid(0, widgetstyle.ColumnMedium, widgetstyle.Space2)).Validate()
	if len(errs) == 0 {
		t.Fatal("Grid(0, …) must fail Validate(): a grid with no column cap is not a grid")
	}
}

// Tiles keeps a tile at its own size (auto-fill): two photos in a wide row stay two thumbnails instead of
// stretching to half the row each, as Grid's auto-fit would.
func TestTilesKeepTheirSizeInAWideRow(t *testing.T) {
	w := testWidget{name: "w", kind: widget.Region}

	s := widgetstyle.For(w).Root(widgetstyle.Tiles(widgetstyle.ColumnThumbnail, widgetstyle.Space2)).Stylesheet().String()

	for _, want := range []string{
		"grid-template-columns: repeat(auto-fill, minmax(min(var(--track), 100%), 1fr));",
		"--track: var(--column-thumbnail",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("expected %q, got:\n%s", want, s)
		}
	}
}
