package widgetstyle

import (
	"strings"
	"testing"

	"webtyp.com/widget"
)

type truncateWidget struct{}

func (truncateWidget) WidgetName() widget.Name { return "truncate" }
func (truncateWidget) WidgetKind() widget.Kind { return widget.Region }

// Truncate cuts the text to one line with an ellipsis, so a long name never grows its row.
func TestTruncate_CutsTextToOneLine(t *testing.T) {
	css := For(truncateWidget{}).Part("name", Truncate()).Stylesheet().String()
	for _, want := range []string{"text-overflow: ellipsis;", "white-space: nowrap;", "overflow: hidden;", "min-width: 0;"} {
		if !strings.Contains(css, want) {
			t.Fatalf("Truncate must emit %q, got:\n%s", want, css)
		}
	}
}
