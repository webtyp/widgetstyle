package main

import (
	"webtyp.com/fmt"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type MyWidget struct{}

func (w *MyWidget) WidgetName() widget.Name { return widget.Name("my-button") }
func (w *MyWidget) WidgetKind() widget.Kind { return widget.Region }

func main() {
	wd := &MyWidget{}
	sheet := widgetstyle.For(wd).
		Root(widgetstyle.As(widgetstyle.Primary), widgetstyle.Pad(widgetstyle.Space4)).
		Part("label", widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold))

	cssOut := sheet.Stylesheet().String()
	fmt.Println(cssOut)
}
