package ui

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestStyleBuilderFields(t *testing.T) {
	tests := []struct {
		name string
		got  core.Style
		want core.Style
	}{
		{"Grow", NewStyle().Grow(2).Style(), core.Style{FlexGrow: 2}},
		{"Shrink", NewStyle().Shrink(0.5).Style(), core.Style{FlexShrink: core.Shrink(0.5)}},
		{"Gap", NewStyle().Gap(8).Style(), core.Style{Gap: 8}},
		{"RowGap", NewStyle().RowGap(4).Style(), core.Style{RowGap: 4}},
		{"ColumnGap", NewStyle().ColumnGap(6).Style(), core.Style{ColumnGap: 6}},
		{"Padding", NewStyle().Padding(core.All(8)).Style(), core.Style{Padding: core.All(8)}},
		{"Margin", NewStyle().Margin(core.Edges{Top: 2, Left: 4}).Style(), core.Style{Margin: core.Edges{Top: 2, Left: 4}}},
		{"Width", NewStyle().Width(core.Pt(120)).Style(), core.Style{Width: core.Pt(120)}},
		{"Height", NewStyle().Height(core.Pct(50)).Style(), core.Style{Height: core.Pct(50)}},
		{"MinWidth", NewStyle().MinWidth(core.Pt(40)).Style(), core.Style{MinWidth: core.Pt(40)}},
		{"MinHeight", NewStyle().MinHeight(core.Pt(32)).Style(), core.Style{MinHeight: core.Pt(32)}},
		{"MaxWidth", NewStyle().MaxWidth(core.Pt(320)).Style(), core.Style{MaxWidth: core.Pt(320)}},
		{"MaxHeight", NewStyle().MaxHeight(core.Pt(240)).Style(), core.Style{MaxHeight: core.Pt(240)}},
		{"AlignItems", NewStyle().AlignItems(core.AlignCenter).Style(), core.Style{AlignItems: core.AlignCenter}},
		{"AlignSelf", NewStyle().AlignSelf(core.AlignEnd).Style(), core.Style{AlignSelf: core.AlignEnd}},
		{"JustifyContent", NewStyle().JustifyContent(core.JustifySpaceBetween).Style(), core.Style{JustifyContent: core.JustifySpaceBetween}},
		{"Background", NewStyle().Background(core.RGB(0x123456)).Style(), core.Style{Background: core.RGB(0x123456)}},
		{"CornerRadius", NewStyle().CornerRadius(8).Style(), core.Style{CornerRadius: 8}},
		{"BorderWidth", NewStyle().BorderWidth(1).Style(), core.Style{BorderWidth: 1}},
		{"BorderColor", NewStyle().BorderColor(core.RGBA(0xabcdef, 0.5)).Style(), core.Style{BorderColor: core.RGBA(0xabcdef, 0.5)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Fatalf("%s = %+v, want %+v", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestStyleBuilderChain(t *testing.T) {
	if !NewStyle().Style().IsZero() {
		t.Fatal("NewStyle is not empty")
	}
	if !(StyleBuilder{}).With(core.Style{}).Style().IsZero() {
		t.Fatal("zero StyleBuilder is not empty")
	}
	base := NewStyle()
	chain := base.Grow(1).Gap(8).Padding(core.All(4))
	if !base.Style().IsZero() {
		t.Fatal("chaining changed the builder it started from")
	}
	want := core.Style{FlexGrow: 1, Gap: 8, Padding: core.All(4)}
	if got := chain.Style(); !reflect.DeepEqual(got, want) {
		t.Fatalf("chain = %+v, want %+v", got, want)
	}
	if got := base.Gap(2).Style(); !reflect.DeepEqual(got, core.Style{Gap: 2}) {
		t.Fatalf("reused builder = %+v, want Gap 2 only", got)
	}
	if got := chain.Gap(12).Style(); got.Gap != 12 || got.FlexGrow != 1 || got.Padding != core.All(4) {
		t.Fatalf("chained override = %+v, want Gap 12 with the other fields kept", got)
	}
}

func TestStyleBuilderWith(t *testing.T) {
	raw := core.Style{Position: core.Absolute, Top: core.Pt(8), ZIndex: 2, Hover: &core.Style{Opacity: core.Alpha(0.5)}}
	got := NewStyle().With(raw).Gap(4).Style()
	want := core.Style{Position: core.Absolute, Top: core.Pt(8), ZIndex: 2, Gap: 4, Hover: &core.Style{Opacity: core.Alpha(0.5)}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("With = %+v, want %+v", got, want)
	}
	if got := NewStyle().With(core.Style{Gap: 9}).With(core.Style{Width: core.Pt(10)}).Style(); got.Gap != 9 || got.Width != core.Pt(10) {
		t.Fatalf("With chain = %+v, want Gap 9 and Width 10", got)
	}
	replaced := NewStyle().Gap(4).With(core.Style{Gap: 10}).Style()
	if replaced.Gap != 10 {
		t.Fatalf("With did not replace Gap: %v", replaced.Gap)
	}
}
