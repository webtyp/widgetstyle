package widgetstyle

import "webtyp.com/css"

// Scroll-driven motion for public pages (AppearOnScroll, ParallaxOnScroll) and
// the pinned glass band (StickyGlass). The timeline is the scroll position
// itself, so there is no JavaScript and nothing to keep in sync.
//
// Fallback without `animation-timeline` support: the shorthand resets
// animation-duration to 0s and `both` holds the last keyframe, so the element
// shows in its final, resting state — the same trick scrollCueDecls relies on.

const (
	appearKeyframesName   = "tw-appear"
	parallaxKeyframesName = "tw-parallax"
)

// appearOnScrollDecls: `translate` and `scale`, not `transform`, so a
// Lift()/Zoom() cue on the same element composes with it instead of being
// frozen by `fill: both`. Eased out, so the block decelerates into place
// instead of tracking the wheel linearly. The range ends at cover 30%: the
// block has fully arrived while still in the lower part of the screen, never
// half-faded where the reader is looking.
func appearOnScrollDecls() []string {
	return []string{
		"animation: " + appearKeyframesName + " " + css.EaseOut.Var() + " both;",
		"animation-timeline: view();",
		"animation-range: entry 0% cover 30%;",
	}
}

func appearKeyframesCSS() string {
	return "@keyframes " + appearKeyframesName + " {\n" +
		"  from { opacity: 0; translate: 0 " + css.Space8.Var() + "; scale: 0.96; }\n" +
		"  to { opacity: 1; translate: none; scale: none; }\n" +
		"}\n\n"
}

// parallaxTimelineName names the view timeline the layer's PARENT publishes.
// The layer cannot use view() on itself: the parent clips it (overflow:
// hidden), which makes the parent the layer's nearest scroll container — a
// box that never scrolls, so the timeline would never move. The parent's own
// view timeline is measured against the real page scroller, and a named
// timeline is visible to its descendants.
const parallaxTimelineName = "--tw-parallax"

// parallaxOnScrollDecls: the exit range starts when the parent's top edge
// reaches the top of the scrollport, so the strip the drift uncovers is always
// above the visible area.
func parallaxOnScrollDecls() []string {
	return []string{
		"animation: " + parallaxKeyframesName + " linear both;",
		"animation-timeline: " + parallaxTimelineName + ";",
		"animation-range: exit 0% exit 100%;",
	}
}

// parallaxTimelineCSS publishes the named view timeline on the parent of every
// ParallaxOnScroll layer, whatever element that parent is.
func (s *Sheet) parallaxTimelineCSS() string {
	var sels []string
	if s.rootRule.hasParallax {
		sels = append(sels, ":has(> "+selectorOf(s.widget.WidgetName(), "")+")")
	}
	for _, p := range s.sortedParts() {
		if s.partRules[p].hasParallax {
			sels = append(sels, ":has(> "+selectorOf(s.widget.WidgetName(), p)+")")
		}
	}
	if len(sels) == 0 {
		return ""
	}
	return formatRule(sels, []string{"view-timeline: " + parallaxTimelineName + ";"})
}

func parallaxKeyframesCSS() string {
	return "@keyframes " + parallaxKeyframesName + " {\n" +
		"  from { translate: none; }\n" +
		"  to { translate: 0 40%; }\n" +
		"}\n\n"
}

func stickyGlassDecls() []string {
	return []string{
		"position: sticky;",
		"top: 0;",
		"background-color: color-mix(in srgb, " + css.ColorBackground.Var() + " 80%, transparent);",
		"color: " + css.ColorOnSurface.Var() + ";",
		"-webkit-backdrop-filter: blur(" + css.VeilBlur.Var() + ");",
		"backdrop-filter: blur(" + css.VeilBlur.Var() + ");",
	}
}

// usedScrollMotion reports which scroll-driven @keyframes the sheet needs, so
// each is emitted once and only when used.
func (s *Sheet) usedScrollMotion() (appear, parallax bool) {
	check := func(r rule) {
		appear = appear || r.hasAppear
		parallax = parallax || r.hasParallax
	}
	check(s.rootRule)
	for _, r := range s.partRules {
		check(r)
	}
	for _, r := range s.deviceRules {
		check(r)
	}
	for _, r := range s.stateRules {
		check(r)
	}
	for _, r := range s.cueRules {
		check(r)
	}
	return appear, parallax
}

// smoothScrollCSS: the document scroller glides while an element marked
// SmoothScroll is on the page — :root:has(), since the scroller is the root
// element, which no widget selector reaches. Only without reduced motion.
func (s *Sheet) smoothScrollCSS() string {
	var sels []string
	if s.rootRule.smoothScroll {
		sels = append(sels, ":root:has("+selectorOf(s.widget.WidgetName(), "")+")")
	}
	for _, p := range s.sortedParts() {
		if s.partRules[p].smoothScroll {
			sels = append(sels, ":root:has("+selectorOf(s.widget.WidgetName(), p)+")")
		}
	}
	if len(sels) == 0 {
		return ""
	}
	return "@media (prefers-reduced-motion: no-preference) {\n" + formatRule(sels, []string{"scroll-behavior: smooth;"}) + "}\n\n"
}
