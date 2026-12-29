package widgetstyle

import (
	"webtyp.com/css"
	"webtyp.com/widget"
)

func selectorOf(name widget.Name, part widget.Part) string {
	if part == "" {
		return "." + string(name)
	}
	return "." + string(name) + "__" + string(part)
}

func cuePseudo(c widget.Cue) string {
	switch c {
	case widget.Hover:
		return ":hover"
	case widget.Focus:
		return ":focus-visible"
	case widget.Press:
		return ":active"
	case widget.Target:
		return ":target"
	case widget.FocusWithin:
		return ":focus-within"
	default:
		return ""
	}
}

func displayFor(f flowType) string {
	switch f {
	case flowStack, flowRow, flowScrollRow, flowMediaBox, flowCover, flowTwoCardStrip:
		return "flex"
	case flowGrid, flowFillCentered, flowTiles:
		return "grid"
	case flowSplit, flowSidebar:
		// Both emit display:flex in @layer primitives. Saying "grid" here would
		// win from @layer states and strand every flex-basis/flex-grow the
		// primitive laid down.
		return "flex"
	default:
		return "block"
	}
}

// animatedReveal reports whether the rule pairs RevealedBy with a real
// motion: Animate(m) on the same rule upgrades the instant display swap into
// a choreographed fade — entry and exit alike. MotionNone, or no Animate at
// all, keeps the instant swap RevealedBy has always emitted. Drawer rules
// are excluded: Drawer owns its own slide choreography already.
func (r rule) animatedReveal() bool {
	return r.hasRevealed && !r.hasDrawer && r.hasMotion && r.motion != MotionNone
}

func layerVar(l widget.Layer) string {
	switch l {
	case widget.LayerBase:
		return css.ZBase.Var()
	case widget.LayerDropdown:
		return css.ZDropdown.Var()
	case widget.LayerSticky:
		return css.ZSticky.Var()
	case widget.LayerModal:
		return css.ZModal.Var()
	case widget.LayerToast:
		return css.ZToast.Var()
	case widget.LayerTooltip:
		return css.ZTooltip.Var()
	default:
		return css.ZBase.Var()
	}
}

// stackingFor is the package's ONLY source of a z-index value. An element
// taken out of the flow must never be left at `auto`: auto means "whatever
// the DOM order and the engine's compositor happen to do" — the silent
// failure of the OnEdge-under-the-input bug, where Safari composites a UA
// form control over an auto-z-index sibling that every other engine painted
// on top. Three declared levels exist:
//
//   - local (1): chrome that rides on its own widget's content — OnEdge, and
//     Parent-scoped Docked/Backdrop/EdgeStrip. Deliberately NOT the overlay
//     layer: overlay tokens start at --z-dropdown (100+), and a chip level
//     with a real dropdown would tie it and win on DOM order, rendering
//     under it. The same applies to a Parent backdrop: on the overlay layer
//     a dialog's click-catcher outranked its own panel, and the blur it
//     carried blurred the very thing it was meant to isolate.
//   - chrome (var(--z-chrome)): the screen's fixed structure — the
//     ExpandOnHover rail. Above the content, below every overlay.
//   - overlay (var(--z-dropdown) and up, via Kind.Layer()): real overlays —
//     Flyout, Drawer, Backdrop(Viewport), Docked(Viewport),
//     EdgeStrip(Viewport).
//
// Returns "" only when nothing in the rule is out of flow; the emitter then
// emits nothing, and Validate() flags an out-of-flow rule whose level came
// back unresolvable.
// foregroundStacking lifts in-flow content over a local Backdrop: the local
// level (1), so DOM order decides among equals and no overlay is outranked.
const foregroundStacking = "z-index: 1;"

// autoRotateStacking defines the three local stacking slots inside an isolated
// AutoRotate() container so the outgoing slide fades out over the incoming one
// with zero empty gap between slots.
const (
	autoRotateIdleStack    = "z-index: 1;"
	autoRotateActiveStack  = "z-index: 2;"
	autoRotateFadeOutStack = "z-index: 3;"
)

func stackingFor(r rule, layer widget.Layer) string {
	switch {
	case r.stickyGlass:
		// A pinned page band: above the content it scrolls over, below every
		// overlay (dropdowns, dialogs) that may open from inside it.
		return "z-index: " + css.ZSticky.Var() + ";"
	case r.hasExpandOnHover:
		// A rail is the screen's fixed structure, not an overlay: on the
		// overlay layer it tied with any Flyout of the same Kind and, later in
		// the HTML, covered the user menu's panel.
		return "z-index: " + css.ZChrome.Var() + ";"
	case r.hasOnEdge:
		return "z-index: 1;"
	case r.hasDocked && r.dockedScope == Parent:
		return "z-index: 1;"
	case r.hasEdgeStrip && r.edgeStripScope == Parent:
		return "z-index: 1;"
	case r.hasBackdrop && r.backdropScope == Parent:
		return "z-index: 1;"
	case r.hasDrawer:
		return "z-index: " + layerVar(layer) + ";"
	case r.hasFloatMiddle:
		return "z-index: " + layerVar(layer) + ";"
	case r.hasDocked && r.dockedScope == Viewport:
		return "z-index: " + layerVar(layer) + ";"
	case r.hasEdgeStrip && r.edgeStripScope == Viewport:
		return "z-index: " + layerVar(layer) + ";"
	case r.hasFlyout:
		return "z-index: " + layerVar(layer) + ";"
	case r.hasBackdrop && r.backdropScope == Viewport:
		return "z-index: " + layerVar(layer) + ";"
	default:
		return ""
	}
}

// The custom properties the floating-chrome seam is built on: a FloatingChrome
// host declares the strip it occupies along its edge, and every Scroll()
// region descendant reserves it through var(--floating-<edge>, 0px). They are
// DSL-owned variables crossing a component boundary, so they are not css
// tokens — the drift guard knows them by name.
const (
	floatingTopVar    = "--floating-top"
	floatingBottomVar = "--floating-bottom"
)

// floatingPadDecls are the reservations a Scroll() region carries: whatever a
// FloatingChrome ancestor declares it occupies along the region's edges —
// nothing declared means 0px, which is the default padding anyway, so the
// cost of the seam for authors who do not use it is zero.
func floatingPadDecls() []string {
	return []string{
		"padding-block-start: var(" + floatingTopVar + ", 0px);",
		"padding-block-end: var(" + floatingBottomVar + ", 0px);",
	}
}

// scrollPadDecls is what a Scroll() region reserves on its block edges: the FloatingChrome strip, its own ScrollGutter
// and the seat of a chip that hangs from its last (or first) child (ChipSeat), all in ONE calc. A later layer can then
// never override one without the others — see ScrollGutter's doc for why that distinction matters. A region with
// neither gutter nor seat keeps the plain floatingPadDecls.
func scrollPadDecls(r rule) []string {
	if !r.hasScrollGutter && !r.hasChipSeat {
		return floatingPadDecls()
	}
	reserve := func(edge Edge, floating string) string {
		sum := "var(" + floating + ", 0px)"
		if r.hasScrollGutter {
			sum += " + " + spaceLen(r.scrollGutter)
		}
		if r.hasChipSeat && r.chipSeatEdge == edge {
			sum += " + 0.5 * " + css.ChipHeight.Var()
		}
		return "calc(" + sum + ");"
	}
	return []string{
		"padding-block-start: " + reserve(EdgeTop, floatingTopVar),
		"padding-block-end: " + reserve(EdgeBottom, floatingBottomVar),
	}
}

func sidebarRailSel(sel string, side Side) string {
	if side == SideStart {
		return sel + " > :first-child"
	}
	return sel + " > :last-child"
}

func sidebarContentSel(sel string, side Side) string {
	if side == SideStart {
		return sel + " > :last-child"
	}
	return sel + " > :first-child"
}
