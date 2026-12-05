package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func TestRecedeAndPassThrough(t *testing.T) {
	w := testWidget{name: "map", kind: widget.Tabs}
	got := widgetstyle.For(w).
		Part("layer", widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, "layer", widgetstyle.Recede(widgetstyle.Dim), widgetstyle.PassThrough()).
		Part("card", widgetstyle.As(widgetstyle.Panel)).
		When(widget.Receded, "card", widgetstyle.Recede(widgetstyle.DimBlur)).
		Stylesheet().String()

	for _, want := range []string{
		`.map__layer[data-receded="true"]`,
		`opacity: 0.42;`,
		`pointer-events: none;`,
		`.map__card[data-receded="true"]`,
		`filter: blur(1.5px);`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in emitted CSS:\n%s", want, got)
		}
	}
}
