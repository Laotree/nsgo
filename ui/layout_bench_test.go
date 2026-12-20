package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

var benchLayoutView core.View

func BenchmarkViewLiteralLayout(b *testing.B) {
	a, child := core.Text{Content: "a"}, core.Text{Content: "b"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutView = core.View{
			Style:    core.Style{Direction: core.Row, FlexGrow: 1, Gap: 2},
			Children: []core.Node{a, child},
		}
	}
}

func BenchmarkRowWithStyleBuilder(b *testing.B) {
	s := NewStyle()
	a, child := core.Text{Content: "a"}, core.Text{Content: "b"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutView = Row(Style(s.Grow(1), s.Gap(2)), Children(a, child))
	}
}
