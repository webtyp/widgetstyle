// Package style is the stylesheet engine for visual components.
//
// It is build-time code: it only runs while sitec builds the site, from a component's buildassets/css.go, and never
// ships. The blank import of webtyp.com/buildassets marks it so: sitec refuses a page or edge module that reaches it,
// naming the chain of imports (BUILD_DESTINATIONS D34).
package widgetstyle

import _ "webtyp.com/buildassets"
