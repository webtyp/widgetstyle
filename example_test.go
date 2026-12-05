package widgetstyle_test

import (
	"fmt"

	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type myButton struct{}

func (b *myButton) WidgetName() widget.Name { return widget.Name("btn") }
func (b *myButton) WidgetKind() widget.Kind { return widget.Region }

func ExampleFor() {
	btn := &myButton{}
	sheet := widgetstyle.For(btn).
		Root(widgetstyle.As(widgetstyle.Primary))

	fmt.Println(sheet.Parts())
	// Output: []
}

func ExampleStack() {
	btn := &myButton{}
	_ = widgetstyle.For(btn).
		Root(widgetstyle.Stack(widgetstyle.Space4))
}

func ExampleSplit() {
	btn := &myButton{}
	_ = widgetstyle.For(btn).
		Root(widgetstyle.Split(widgetstyle.SplitTwoThirds, widgetstyle.Space3))
}

func ExampleInteractive() {
	btn := &myButton{}
	_ = widgetstyle.For(btn).
		Root(widgetstyle.Interactive(widgetstyle.Primary))
}

func ExampleRevealedBy() {
	btn := &myButton{}
	_ = widgetstyle.For(btn).
		Part("menu", widgetstyle.RevealedBy(widget.Open))
}

func ExampleBackdrop() {
	btn := &myButton{}
	_ = widgetstyle.For(btn).
		Part("overlay", widgetstyle.Backdrop(widgetstyle.Viewport), widgetstyle.Veil())
}
