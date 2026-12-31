package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// ScrollToEnd on a list in its parent's viewport keeps following the measured
// end as rows are measured, for estimates below and above the real size, with
// content after the list and animated or not.
func TestListInParentsViewportScrollsToEnd(t *testing.T) {
	const viewport = 400
	for _, tc := range []struct {
		name      string
		estimated core.Points
		after     core.Points
		animated  bool
	}{
		{"below", 25, 0, false},
		{"below after", 25, 100, false},
		{"below animated", 25, 0, true},
		{"below after animated", 25, 100, true},
		{"above", 50, 0, false},
		{"above after", 50, 100, false},
		{"above animated", 50, 0, true},
		{"above after animated", 50, 100, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref core.Ref
			children := []core.Node{
				core.List{Ref: &ref, TestID: "list", Viewport: core.ListViewportParent,
					EstimatedSize: tc.estimated, Count: func() int { return 60 }, Row: rows(fixed(40))},
			}
			if tc.after > 0 {
				children = append(children, core.View{Style: core.Style{Height: core.Pt(tc.after)}})
			}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.Scroll{TestID: "page", Style: core.Style{Height: core.Pt(viewport)}, Children: children}
			}, nsgotest.Size(300, viewport))
			ref.ScrollToEnd(tc.animated)
			app.Settle()
			page, list := app.Find("id:page"), app.Find("id:list")
			want := float32(list.Frame.Size.Height) - viewport
			if got := float32(page.Offset.Y); got != want {
				t.Errorf("page offset %v, want %v", got, want)
			}
			last, ok := cell(app, 59)
			if !ok {
				t.Fatalf("the last row is not mounted\n%s", app.Dump())
			}
			if got := float32(last.Frame.Origin.Y+last.Frame.Size.Height) - float32(page.Offset.Y); got != viewport {
				t.Errorf("the last row ends at %v, want the viewport's end %v", got, viewport)
			}
		})
	}
}
