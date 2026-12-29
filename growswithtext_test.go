package widgetstyle_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// A text longer than three lines was edited through a small window with its own scrollbar.
func TestGrowsWithTextFollowsItsContent(t *testing.T) {
	out := widgetstyle.For(testWidget{name: "field", kind: widget.Region}).
		Part(widget.Part("textarea"), widgetstyle.GrowsWithText()).
		Stylesheet().String()
	if !strings.Contains(out, "field-sizing: content") {
		t.Fatalf("the text area must take the height of its text, got:\n%s", out)
	}
}
