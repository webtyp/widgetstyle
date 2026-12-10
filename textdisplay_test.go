package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type counterWidget struct{}

func (counterWidget) WidgetName() widget.Name { return widget.Name("counter") }
func (counterWidget) WidgetKind() widget.Kind { return widget.Region }

// A figure read from across the room uses the display size of the theme, never a fixed pixel size.
func TestTextDisplay_UsesTheThemeDisplaySize(t *testing.T) {
	out := widgetstyle.For(counterWidget{}).
		Part(widget.Part("count"), widgetstyle.FontSize(widgetstyle.TextDisplay)).
		Stylesheet().String()
	if !strings.Contains(out, "var(--text-display,") {
		t.Errorf("TextDisplay must use var(--text-display); got:\n%s", out)
	}
}
