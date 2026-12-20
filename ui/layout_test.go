package ui

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestRowAndColumn(t *testing.T) {
	a, b := core.Text{Content: "a"}, core.Text{Content: "b"}
	row := Row(Children(a, b))
	if row.Style.Direction != core.Row || !reflect.DeepEqual(row.Children, []core.Node{a, b}) {
		t.Fatalf("Row = %+v, want row with children a, b", row)
	}
	if row.StyleFunc != nil || row.Class != "" || row.OnPress != nil {
		t.Fatalf("Row set props outside the options: %+v", row)
	}
	col := Column()
	if col.Style.Direction != core.Column || col.Children != nil {
		t.Fatalf("Column() = %+v, want empty column", col)
	}
}

func TestRowColumnStyleExample(t *testing.T) {
	s := NewStyle()
	got := Row(
		Children(
			Column(
				Style(s.Grow(1), s.Gap(2)),
			),
		),
	)
	if got.Style.Direction != core.Row || len(got.Children) != 1 {
		t.Fatalf("Row = %+v, want a row with one child", got)
	}
	child, ok := got.Children[0].(core.View)
	if !ok {
		t.Fatalf("child is %T, want core.View", got.Children[0])
	}
	if child.Style.Direction != core.Column || child.Style.FlexGrow != 1 || child.Style.Gap != 2 {
		t.Fatalf("child = %+v, want column with Grow 1 and Gap 2", child.Style)
	}
}

func TestLayoutOptions(t *testing.T) {
	a, b, c := core.Text{Content: "a"}, core.Text{Content: "b"}, core.Text{Content: "c"}
	children := Children(a, b)
	got := Row(
		children,
		Style(NewStyle().Gap(4)),
		Children(c),
		Style(NewStyle().Gap(8), NewStyle().Padding(core.All(2))),
	)
	want := core.View{
		Style:    core.Style{Direction: core.Row, Gap: 8, Padding: core.All(2)},
		Children: []core.Node{a, b, c},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Row = %+v, want %+v", got, want)
	}
	reused := Column(children, Style(NewStyle().Gap(4)))
	if len(reused.Children) != 2 || reused.Style.Gap != 4 {
		t.Fatalf("reused options = %+v, want two children and Gap 4", reused)
	}
	if len(got.Children) != 3 {
		t.Fatalf("reusing an option changed its first view: %d children", len(got.Children))
	}
	style := Style(NewStyle().Gap(6))
	if a, b := Row(style), Column(style); a.Style.Gap != 6 || b.Style.Gap != 6 || b.Style.Direction != core.Column {
		t.Fatalf("reused style option = %+v, %+v; want Gap 6 on both", a.Style, b.Style)
	}
}

func TestLayoutOptionEdges(t *testing.T) {
	if got := Row(); got.Style.Direction != core.Row {
		t.Fatalf("Row() = %+v, want row", got)
	}
	if got := Row(ViewOption{}); got.Style.Direction != core.Row || got.Children != nil || got.StyleFunc != nil {
		t.Fatalf("Row(zero option) = %+v, want only the row direction", got)
	}
	if got := Row(Children()); got.Children != nil {
		t.Fatalf("Children() added %d children", len(got.Children))
	}
	if got := Column(Style()); got.Style.Direction != core.Column || !reflect.DeepEqual(got.Style, core.Style{Direction: core.Column}) {
		t.Fatalf("Column(Style()) = %+v, want only the column direction", got)
	}
	if got := Row(StyleFunc(nil)); got.StyleFunc != nil {
		t.Fatal("StyleFunc(nil) set a style function")
	}
	if got := Column(Style(NewStyle().With(core.Style{Direction: core.Row}))); got.Style.Direction != core.Row {
		t.Fatalf("explicit Direction = %v, want it to override Column's default", got.Style.Direction)
	}
}

func TestLayoutStyleFuncLastWins(t *testing.T) {
	first := func() core.Style { return core.Style{Gap: 4} }
	second := func() core.Style { return core.Style{Gap: 8} }
	if got := Row(StyleFunc(first)).StyleFunc(); got.Gap != 4 {
		t.Fatalf("StyleFunc = %+v, want Gap 4", got)
	}
	v := Row(StyleFunc(first), StyleFunc(second))
	if v.StyleFunc == nil || v.StyleFunc().Gap != 8 {
		t.Fatalf("StyleFunc = %+v, want Gap 8", v.StyleFunc())
	}
}

func TestLayoutStyleFuncFollowsSignal(t *testing.T) {
	headless(t)
	var gap *core.Signal[core.Points]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		gap = core.NewSignal(cx, core.Points(4))
		return Row(
			Style(NewStyle().Gap(2)),
			StyleFunc(func() core.Style { return core.Style{Gap: gap.Get()} }),
			Children(
				core.View{TestID: "first", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
				core.View{TestID: "second", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
			),
		)
	})
	first := app.Find("id:first")
	second := app.Find("id:second")
	gapOf := func() float32 {
		first, second := app.Find("id:first"), app.Find("id:second")
		return float32(second.Frame.Origin.X - first.Frame.Origin.X - first.Frame.Size.Width)
	}
	if got := gapOf(); got != 4 {
		t.Fatalf("gap = %v, want 4", got)
	}
	app.Post(func() { gap.Set(12) })
	app.Settle()
	if got := gapOf(); got != 12 {
		t.Fatalf("gap after signal = %v, want 12", got)
	}
	if app.Find("id:first").ID != first.ID || app.Find("id:second").ID != second.ID {
		t.Fatal("style update remounted the children")
	}
}
