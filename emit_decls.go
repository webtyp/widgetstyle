package widgetstyle

import (
	"sort"

	"webtyp.com/css"
	"webtyp.com/fmt"
	"webtyp.com/widget"
)

func (r rule) Decls(layer widget.Layer) []string {
	var decls []string

	if r.fitInside {
		decls = append(decls, "inline-size: 100%;", "block-size: 100%;", "min-block-size: 0;", "object-fit: contain;")
	}

	// as an inherited custom property: any Scroll() descendant — in this
	// widget or another — reserves it through var(--floating-bottom, 0px).
	if r.hasFloatingChrome {
		name := floatingBottomVar
		if r.floatingChromeEdge == EdgeTop {
			name = floatingTopVar
		}
		decls = append(decls, name+": calc("+iconSizeValue(r.floatingChromeSize)+" + 2 * "+spaceLen(r.floatingChromeGap)+");")
	}

	if r.hasFlow {
		switch r.flowType {
		case flowStack:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
		case flowRow:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
		case flowSplit:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			decls = append(decls, "--ratio: "+splitRatioValue(r.flowRatio)+";")
		case flowGrid:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			decls = append(decls, "--track: "+columnWidthValue(r.flowWidth)+";")
			decls = append(decls, "--cols: "+fmt.Sprint(r.flowCols)+";")
		case flowTiles:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			decls = append(decls, "--track: "+columnWidthValue(r.flowWidth)+";")
		case flowFixedGrid:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			decls = append(decls, "--cols: "+fmt.Sprint(r.flowCols)+";")
		case flowCenter:
			if r.hasSize {
				decls = append(decls, "--max-width: "+sizeValue(r.size)+";")
			} else {
				decls = append(decls, "--max-width: "+css.MaxWReadable.Var()+";")
			}
		case flowScrollRow:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			if r.pagesInView > 0 {
				decls = append(decls, "--page: calc((100% - "+fmt.Sprint(r.pagesInView-1)+" * var(--gap)) / "+fmt.Sprint(r.pagesInView)+");")
			}
		case flowMediaBox:
			decls = append(decls, "--ratio: "+aspectValue(r.flowAspect)+";")
		case flowSidebar:
			decls = append(decls, "--gap: "+spaceVar(r.flowGap)+";")
			decls = append(decls, "--rail: "+railVar(r.flowRail)+";")
		}
	}

	decls = append(decls, r.surfaceDecls()...)
	decls = append(decls, r.paintDecls()...)

	// Interactive() is the DSL's own declaration that this part answers to
	// hover/focus/press — i.e. it is clickable by construction, not by a
	// per-widget styling choice. cursor: pointer is the mechanical consequence
	// of that flag, so it belongs here once instead of being repeated (and
	// inevitably forgotten somewhere) in every component that calls
	// Interactive().
	if r.interactive {
		decls = append(decls, "cursor: pointer;")
	}

	if r.hasPad {
		decls = append(decls, "padding: "+spaceVar(r.pad)+";")
	}
	if r.hasPadEdge {
		if r.padEdge == EdgeTop {
			decls = append(decls, "padding-block-start: "+spaceVar(r.padEdgeSpace)+";")
		} else {
			decls = append(decls, "padding-block-end: "+spaceVar(r.padEdgeSpace)+";")
		}
	}
	if r.hasChipSeat && !r.scroll { // a scroll region folds it into its reservation: scrollPadDecls
		if r.chipSeatEdge == EdgeTop {
			decls = append(decls, "padding-block-start: calc(0.5 * "+css.ChipHeight.Var()+");")
		} else {
			decls = append(decls, "padding-block-end: calc(0.5 * "+css.ChipHeight.Var()+");")
		}
	}
	if r.hasPadInline {
		decls = append(decls, "padding-inline: "+spaceVar(r.padInline)+";")
	}
	if r.hasRound {
		decls = append(decls, "border-radius: "+radiusVar(r.round)+";")
	}
	if r.hasSize {
		if !r.hasFlow || r.flowType != flowCenter {
			decls = append(decls, "width: "+sizeValue(r.size)+";")
		}
	}
	if r.spanFull {
		decls = append(decls, "grid-column: 1 / -1;", "flex-basis: 100%;")
	}
	// After hasSize, before the intrinsic boxes: a cap is the one sizing
	// declaration that must survive whatever an inner Scroll() asks for, and
	// max-block-size cannot be beaten by the height: 100% Scroll() emits.
	if r.hasCapped {
		decls = append(decls, "max-block-size: "+extentValue(r.capped)+";")
		// A box of fixed aspect ratio keeps it under the cap: its width shrinks with its height instead of staying
		// full and leaving bands beside a picture that no longer fills it.
		if r.hasFlow && r.flowType == flowMediaBox {
			decls = append(decls, "max-inline-size: calc("+extentValue(r.capped)+" * "+aspectValue(r.flowAspect)+");")
		}
	}
	if r.hasIcon {
		v := iconSizeValue(r.icon)
		decls = append(decls, "width: "+v+";")
		decls = append(decls, "height: "+v+";")
		decls = append(decls, "flex-shrink: 0;")
	}
	if r.typeface {
		decls = append(decls, "font-family: "+css.FontSans.Var()+";")
	}
	if r.hasTextSize {
		decls = append(decls, "font-size: "+textSizeVar(r.textSize)+";")
		if r.textSize == TextHero {
			decls = append(decls, "line-height: 1.05;", "letter-spacing: -0.03em;")
		}
	}
	if r.hasWeight {
		decls = append(decls, "font-weight: "+weightVar(r.weight)+";")
	}
	if r.hasMotion {
		if r.animatedReveal() {
			decls = append(decls, revealTransitionDecls(r.motion)...)
		} else {
			decls = append(decls, "transition: "+motionValue(r.motion)+";")
		}
	}

	if r.hasSurfaceMotion {
		d := css.DurationBase.Var() + " " + css.EaseOut.Var()
		decls = append(decls, "transition: transform "+d+", box-shadow "+d+", border-color "+d+";")
	}
	if r.hasLift {
		decls = append(decls, "transform: translateY(calc(-1 * "+css.Space1.Var()+"));")
	}
	if r.hasZoom {
		decls = append(decls, "transform: scale(1.04);")
	}
	if r.hasAppear {
		decls = append(decls, appearOnScrollDecls()...)
	}
	if r.hasParallax {
		decls = append(decls, parallaxOnScrollDecls()...)
	}
	if r.growsWithText {
		decls = append(decls, growsWithTextDecls()...)
	}
	if r.swatch {
		decls = append(decls, "aspect-ratio: 1;", "background-color: "+css.ToneColor.Var()+";")
	}
	if r.hasScrollClear {
		clear := spaceLen(r.scrollClear[0])
		for _, s := range r.scrollClear[1:] {
			clear += " + " + spaceLen(s)
		}
		if len(r.scrollClear) > 1 {
			clear = "calc(" + clear + ")"
		}
		decls = append(decls, "scroll-margin-top: "+clear+";")
	}
	if r.stickyGlass {
		decls = append(decls, stickyGlassDecls()...)
		if z := stackingFor(r, layer); z != "" {
			decls = append(decls, z)
		}
	}
	if r.hasRotate {
		decls = append(decls, "transform: rotate("+turnValue(r.rotate)+");")
	}
	if r.hasRecede {
		decls = append(decls,
			"opacity: 0.42;",
			"transition: opacity "+css.DurationFast.Var()+" "+css.EaseInOut.Var()+", filter "+css.DurationFast.Var()+" "+css.EaseInOut.Var()+";",
		)
		if r.recedeLevel == DimBlur {
			decls = append(decls, "filter: blur(1.5px);")
		}
	}
	if r.passThrough {
		decls = append(decls, "pointer-events: none;")
	}
	if r.hasPivot {
		decls = append(decls, "transform-box: fill-box;", "transform-origin: "+r.pivot+";")
	} else if r.hasWave {
		decls = append(decls, "transform-box: fill-box;", "transform-origin: 50% 100%;")
	} else if r.hasPulse {
		decls = append(decls, "transform-box: fill-box;", "transform-origin: center;")
	} else if r.hasBlink {
		decls = append(decls, "transform-box: fill-box;", "transform-origin: center;")
	} else if r.hasBreathe {
		decls = append(decls, "transform-box: fill-box;", "transform-origin: 50% 100%;")
	}
	if r.hasSlide {
		decls = append(decls, "width: 40%;", "animation: tw-slide 1.4s ease-in-out infinite;")
	}
	if r.hasWave {
		decls = append(decls, "animation: tw-wave 1s ease-in-out infinite;")
	} else if r.hasPulse {
		decls = append(decls, "animation: tw-pulse 2s ease-in-out infinite;")
	} else if r.hasBlink {
		decls = append(decls, "animation: tw-blink 4s ease-in-out infinite;")
	} else if r.hasBreathe {
		decls = append(decls, "animation: tw-breathe 4s ease-in-out infinite;")
	} else if r.hasFrame {
		ms := 150
		if r.frameCadence == CadenceSlow {
			ms = 400
		}
		duration := r.frameCount * ms
		delay := -(((r.frameCount - r.frameIndex) % r.frameCount) * ms)

		decls = append(decls,
			"animation-name: tw-frame-"+fmt.Sprint(r.frameCount)+";",
			"animation-duration: "+fmt.Sprint(duration)+"ms;",
			"animation-timing-function: step-end;",
			"animation-delay: "+fmt.Sprint(delay)+"ms;",
			"animation-iteration-count: infinite;",
		)
	}

	decls = append(decls, r.placementDecls(layer)...)

	if r.hasRevealed && !r.hasDrawer {
		decls = append(decls, "display: none;")
		if r.animatedReveal() {
			decls = append(decls, "opacity: 0;")
		}
	}

	if r.shown {
		decls = append(decls, "display: "+displayFor(r.flowType)+";")
	}

	if r.hidden {
		decls = append(decls, "display: none;")
	}

	if r.noBox {
		decls = append(decls, "display: contents;")
	}

	return decls
}

// fillAndGrowDecls grow into the parent's free height and never shrink below the content: inside a flex column of
// definite height the result is max(parent, content), and it is definite, so a child's height: 100% resolves
// against it (CSS Flexbox §9.8). align-self: stretch fills the width too, even in a parent that centres its
// children (CenterContent): a replaced element such as an <iframe> would otherwise keep its 300 px default.
var fillAndGrowDecls = []string{"flex: 1 0 auto;", "align-self: stretch;"}

func primitiveDecls(r rule) []string {
	var decls []string
	if r.fill || r.scroll {
		decls = append(decls, "height: 100%;", "min-height: 0;", "flex-grow: 1;")
	}
	if r.fillAndGrow {
		decls = append(decls, fillAndGrowDecls...)
	}
	if r.scroll {
		decls = append(decls, "overflow-y: auto;")
		// Every scroll region reserves the strip a FloatingChrome ancestor
		// declares it occupies — 0px when nobody declares one. ScrollGutter
		// and ChipSeat fold theirs into that same reservation.
		decls = append(decls, scrollPadDecls(r)...)
	}
	if r.grow {
		decls = append(decls, "flex-grow: 1;", "min-width: 0;")
	}
	if r.giveWay {
		decls = append(decls, "flex: 1 1 0;", "min-width: 0;")
	}
	if r.pushEnd {
		decls = append(decls, "margin-inline-start: auto;")
	}
	if r.keepSize {
		decls = append(decls, "flex-shrink: 0;", "flex-grow: 0;")
	}
	if r.edgeToEdge {
		decls = append(decls, "margin: 0;", "border-radius: 0;")
	}
	if r.hideOverflow {
		decls = append(decls, "overflow: hidden;")
	}
	if r.skipOffscreen {
		decls = append(decls, skipOffscreenDecls()...)
	}
	if r.hasDivider {
		decls = append(decls, dividerDecls(r.dividerSide)...)
	}
	if r.hasDividerBelow {
		decls = append(decls, dividerBelowDecls()...)
	}
	return decls
}

// The hairline declarations, in one place. primitiveDecls is NOT the only
// emitter that needs them: the base-rule path in emit_primitives.go groups
// primitives into shared selectors of its own and has to build the same
// strings, and when the two drifted apart Divider()/DividerBelow() silently
// emitted nothing at all on a base Part rule — the option validated, compiled,
// and produced no CSS. Both callers read these functions now, so a change to
// the hairline lands on every path or on none.
func skipOffscreenDecls() []string {
	return []string{
		"content-visibility: auto;",
		"contain-intrinsic-block-size: auto " + css.ControlHeight.Var() + ";",
	}
}

func dividerDecls(side Side) []string {
	prop := "border-inline-end"
	if side == SideStart {
		prop = "border-inline-start"
	}
	return []string{
		prop + ": " + borderStyle + css.ColorOutline.LightValue() + ";",
		prop + ": " + borderStyle + css.ColorOutline.EnhancedVar() + ";",
	}
}

func dividerBelowDecls() []string {
	return []string{
		"border-block-end: " + borderStyle + css.ColorOutline.LightValue() + ";",
		"border-block-end: " + borderStyle + css.ColorOutline.EnhancedVar() + ";",
	}
}

// The BETWEEN rule draws on the block-START edge, not the end: it is applied
// to every child that HAS a preceding sibling, so the line belongs to the
// boundary above each such child. Drawing it below would need the mirror set
// ("every child that has a following sibling"), which has no CSS selector.
func dividerBetweenDecls() []string {
	return []string{
		"border-block-start: " + borderStyle + css.ColorOutline.LightValue() + ";",
		"border-block-start: " + borderStyle + css.ColorOutline.EnhancedVar() + ";",
	}
}

func (r rule) emitsNothing(layer widget.Layer) bool {
	if len(r.Decls(layer)) > 0 {
		return false
	}
	return !r.hasFlow && !r.fill && !r.fillAndGrow && !r.grow && !r.giveWay && !r.smoothScroll && !r.oneLine && !r.truncate && !r.spanFull && !r.pushEnd && !r.scroll && !r.keepSize && !r.edgeToEdge && !r.hideOverflow && !r.skipOffscreen && !r.hasIcon && !r.controlBox && !r.controlBoxCompact && !r.growsWithText && !r.swatch && !r.hitArea && !r.iconCap && !r.iconCapCompact && !r.logoBox && !r.chipBox && !r.buttonBox && !r.visuallyHidden && !r.hasGlyph && !r.hasPadEdge && !r.hasChipSeat && !r.hasPadInline && !r.startContent && !r.textStart && !r.textCenter && !r.shown && !r.hasRotate && !r.hasWave && !r.hasPulse && !r.hasPivot && !r.hasCapped && !r.hasDivider && !r.hasDividerBelow && !r.hasDividerBetween && !r.hasFloatMiddle && !r.hasPicker && !r.hasBlink && !r.hasSlide && !r.hasBreathe && !r.hasFrame && !r.hasExpandOnHover
}

func formatRule(selectors []string, decls []string) string {
	if len(selectors) == 0 || len(decls) == 0 {
		return ""
	}
	sort.Strings(selectors)
	// Options overlap: Row and StartContent both say display:flex, and both are
	// legitimate on one rule — exact repeats must drop. This used to sort decls
	// first so identical strings landed adjacent, but alphabetical order is not
	// emission order: "padding-block-end:" sorts before "padding:" (- < : in
	// ASCII) regardless of which Option actually ran second, so Pad() followed
	// by PadEdge() — meant to override one edge on top of the general value —
	// silently came out with the shorthand LAST, winning over the longhand it
	// was supposed to lose to. A set-based dedup catches the same exact-string
	// repeats (now non-adjacent ones too, which the old approach missed)
	// without reordering anything: the CSS engine breaks equal-specificity
	// ties by source order, so the sequence Decls() appended in is the one
	// property override intent actually depends on.
	if len(decls) > 1 {
		seen := make(map[string]bool, len(decls))
		uniq := decls[:0]
		for _, d := range decls {
			if !seen[d] {
				seen[d] = true
				uniq = append(uniq, d)
			}
		}
		decls = uniq
	}
	sb := fmt.GetConv()
	defer sb.PutConv()
	sb.WriteString(fmt.JoinSlice(selectors, ", "))
	sb.WriteString(" {\n")
	for _, d := range decls {
		sb.WriteString("  ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}
	sb.WriteString("}\n")
	return sb.GetString(fmt.BuffOut)
}
