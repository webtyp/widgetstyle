# `webtyp/widgetstyle`
<img src="docs/img/badges.svg">

## Why This Exists

A widget's look is written in Go, from its identity ([`webtyp/widget`](https://github.com/webtyp/widget): name, parts, states, kind), with a closed vocabulary — scales, surfaces, flow primitives — so nobody writes a CSS value by hand.

- **Without it:** each component writes class strings and CSS values, and markup and stylesheet drift apart.
- **With it:** `widgetstyle.For(w)` derives every selector from the widget's identity and every value from a [`webtyp/css`](https://github.com/webtyp/css) token.

It is build-time code, like vanilla-extract's `.css.ts`: it runs while `sitec` builds the site and never ships. [doc.go](doc.go) imports `webtyp.com/buildassets`, so `sitec` refuses a page or edge module that reaches it.

## Before You Start

- Call it only from a package's `buildassets/css.go`, as a package function `RenderCSS()`.
- The widget's identity lives in its root, which reaches the browser; this package never does.

## Step-by-Step Guide

1. Declare the identity in the component's root (it reaches the browser):

```go
package masterdetail

import "webtyp.com/widget"

const NameMasterDetail = widget.Name("masterdetail")

type MasterDetail struct{}

func (m *MasterDetail) WidgetName() widget.Name { return NameMasterDetail }
func (m *MasterDetail) WidgetKind() widget.Kind { return widget.Grid }
```

2. Write its stylesheet in `masterdetail/buildassets/css.go` (runs while `sitec` builds):

```go
package buildassets

import (
	"example.com/masterdetail"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&masterdetail.MasterDetail{}).
		Root(widgetstyle.Grid(3, widgetstyle.ColumnNarrow, widgetstyle.Space2), widgetstyle.As(widgetstyle.Page), widgetstyle.Scroll()).
		Part("master", widgetstyle.Stack(widgetstyle.Space1), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3)).
		Part("item", widgetstyle.Row(widgetstyle.Space1), widgetstyle.As(widgetstyle.Subtle), widgetstyle.Interactive(widgetstyle.Subtle)).
		When(widget.Selected, "item", widgetstyle.As(widgetstyle.Highlight)).
		Stylesheet()
}
```

3. Recipes worth knowing: `Heading()` (the one section title inside content), `Paint(s)`/`Ink(s)`/`Line(s)`/`Dashed()` (an SVG drawing coloured from the theme), `Typeface()` (the theme font on a standalone SVG). A missing recipe is a defect here, never hand-composed in a consumer.

## Documentation Map

| Document | What it holds |
|---|---|
| [AGENTS.md](AGENTS.md) | constraints for anyone changing this library |
| [GUIDE.md](GUIDE.md) | decision table: which primitive for which layout |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | the style system, emission guarantees, contract with `sitec` |
| [docs/SPECS.md](docs/SPECS.md) | scales, surfaces, flow primitives, validation |
| [docs/DESIGN.md](docs/DESIGN.md) | why each decision, alternatives rejected |
| [docs/TRADEOFFS.md](docs/TRADEOFFS.md) | what the design buys and costs |
| [docs/MIGRATION.md](docs/MIGRATION.md) | moving a consumer to the closed API |
| [docs/diagrams/BOUNDARIES.md](docs/diagrams/BOUNDARIES.md) | how `css`, `widget`, `widgetstyle` and `sitec` divide the problem |
