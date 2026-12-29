package widgetstyle

import (
	"strings"
	"testing"

	"webtyp.com/css"
)

// Interactive(s) paints hover, focus and press with css.Hover/Focus/Press of s's family colour, which read a property
// css declares in :root for its interactive bases only. A family colour css does not know would read an undeclared
// property: the state would paint nothing.
func TestEveryFamilyHasDeclaredStates(t *testing.T) {
	root := css.RootCSS().String()
	for s := Page; s <= EditingOutline; s++ {
		base := familyBase(s)
		if base.Name == "" {
			continue
		}
		for _, ref := range []string{css.Hover(base), css.Focus(base), css.Press(base)} {
			name := strings.TrimSuffix(strings.TrimPrefix(ref, "var("), ")")
			if !strings.Contains(root, name+":") {
				t.Errorf("%s: its family %s has no declared %s in css.RootCSS()", s, base.Name, name)
			}
		}
	}
}
