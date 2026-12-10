package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type wholePicture struct{}

func (wholePicture) WidgetName() widget.Name { return widget.Name("wholepicture") }
func (wholePicture) WidgetKind() widget.Kind { return widget.Region }

// A picture that fits inside is shown whole: as large as its box allows (a small one grows), never cropped nor
// stretched, whatever width its markup asks for.
func TestFitInside_ShowsThePictureWholeInItsBox(t *testing.T) {
	out := widgetstyle.For(wholePicture{}).
		Part(widget.Part("image"), widgetstyle.FitInside()).
		Stylesheet().String()
	for _, want := range []string{"inline-size: 100%;", "block-size: 100%;", "object-fit: contain;"} {
		if !strings.Contains(out, want) {
			t.Errorf("a picture fitting inside lacks %q in:\n%s", want, out)
		}
	}
}
