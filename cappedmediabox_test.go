package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type cappedPicture struct{}

func (cappedPicture) WidgetName() widget.Name { return widget.Name("cappedpicture") }
func (cappedPicture) WidgetKind() widget.Kind { return widget.Region }

// A 4:3 box capped at half the screen is never taller than the cap and narrows to keep 4:3, so the picture in it
// fills it with no bands beside it.
func TestCappedMediaBox_KeepsItsRatioUnderTheCap(t *testing.T) {
	out := widgetstyle.For(cappedPicture{}).
		Root(widgetstyle.MediaBox(widgetstyle.Aspect4x3), widgetstyle.Capped(widgetstyle.ExtentHalf)).
		Stylesheet().String()
	for _, want := range []string{"max-block-size: 50dvh;", "max-inline-size: calc(50dvh * 4/3);"} {
		if !strings.Contains(out, want) {
			t.Errorf("capped 4:3 box lacks %q in:\n%s", want, out)
		}
	}
}
