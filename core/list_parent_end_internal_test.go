package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A drag on the outer scroll view cancels a parent-viewport list's end pin.
func TestListInParentsViewportEndPinCancelsOnDrag(t *testing.T) {
	var ref Ref
	h := newHost(t, Size{Width: 300, Height: 400}, func(cx *Scope) Node {
		return Scroll{TestID: "page", Style: Style{Height: Pt(400)}, Children: []Node{
			List{Ref: &ref, TestID: "list", Viewport: ListViewportParent, EstimatedSize: 25,
				Count: func() int { return 60 },
				Row: func(cx *Scope, r ListRow) Node {
					return View{Style: Style{Height: Pt(40)}}
				}},
		}}
	})
	h.commit()
	list := h.find("list")
	list.list.st.pin = &listPin{end: true}
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollDragStart, ID: h.find("page").id, Point: driver.Point{}})
	if list.list.st.pin != nil {
		t.Error("a drag on the outer view kept the end pin")
	}
}
