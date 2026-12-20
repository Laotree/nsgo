package ui

import "github.com/nsgo-dev/nsgo/core"

type optionKind uint8

const (
	optionChildren optionKind = iota + 1
	optionStyle
	optionStyleFunc
)

// ViewOption configures a View that Row or Column builds. Create options
// with Children, Style and StyleFunc; the zero value changes nothing.
type ViewOption struct {
	kind      optionKind
	children  []core.Node
	style     core.Style
	styleFunc func() core.Style
}

func (o ViewOption) apply(v *core.View) {
	switch o.kind {
	case optionChildren:
		v.Children = append(v.Children, o.children...)
	case optionStyle:
		v.Style = v.Style.Merge(o.style)
	case optionStyleFunc:
		if o.styleFunc != nil {
			v.StyleFunc = o.styleFunc
		}
	}
}

// Children appends children to the view Row or Column builds.
func Children(children ...core.Node) ViewOption {
	return ViewOption{kind: optionChildren, children: children}
}

// Style merges styles into the view Row or Column builds, in order.
func Style(styles ...StyleBuilder) ViewOption {
	var s core.Style
	for _, style := range styles {
		s = s.Merge(style.Style())
	}
	return ViewOption{kind: optionStyle, style: s}
}

// StyleFunc sets a style that follows what it reads, merged over the
// static Style. A later StyleFunc option replaces an earlier one.
func StyleFunc(fn func() core.Style) ViewOption {
	return ViewOption{kind: optionStyleFunc, styleFunc: fn}
}

// Row returns a View that lays its children in a row.
func Row(options ...ViewOption) core.View {
	return buildView(core.Row, options)
}

// Column returns a View that lays its children in a column.
func Column(options ...ViewOption) core.View {
	return buildView(core.Column, options)
}

func buildView(direction core.FlexDirection, options []ViewOption) core.View {
	v := core.View{Style: core.Style{Direction: direction}}
	for _, o := range options {
		o.apply(&v)
	}
	return v
}
