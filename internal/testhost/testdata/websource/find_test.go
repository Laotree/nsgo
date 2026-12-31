package websource_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFindInPage finds text in a page that runs no script of its own: forward, on past the last match to the first, backward, as the text grows, with its case and not at all, and reads after each step which match the page has selected.
func TestFindInPage(t *testing.T) {
	const words = "Invoice, inventory, invoice, INVOICE"
	app, page := startPage(t, core.WebHTML(`<!doctype html><meta http-equiv="Content-Security-Policy" content="script-src 'none'"><body>`+words+`</body>`, ""))
	page.loaded(t, app, `"`+words+`"`, false)
	type answer struct {
		found core.WebFindResult
		err   error
	}
	find := func(f core.WebFind) answer {
		t.Helper()
		answers := make(chan answer, 2)
		page.scope.Post(func() {
			page.ref.Find(f, func(found core.WebFindResult, err error) { answers <- answer{found, err} })
		})
		app.WaitUntil(10*time.Second, func() bool { return len(answers) > 0 })
		return <-answers
	}
	if nsgotest.Target() == "android" {
		if got := find(core.WebFind{Text: "in"}); core.ErrorCode(got.err) != core.CodeUnavailable {
			t.Errorf("Android answered %+v, want CodeUnavailable", got)
		}
		return
	}
	selected := func() string {
		t.Helper()
		type reply struct {
			json string
			err  error
		}
		replies := make(chan reply, 1)
		page.scope.Post(func() {
			page.ref.Evaluate(`(() => { const s = getSelection(); return s.rangeCount ? s.getRangeAt(0).startOffset + " " + s.toString() : "" })()`, func(json string, err error) { replies <- reply{json, err} })
		})
		app.WaitUntil(10*time.Second, func() bool { return len(replies) > 0 })
		got := <-replies
		if got.err != nil {
			t.Fatal(got.err)
		}
		return got.json
	}
	for _, step := range []struct {
		find     core.WebFind
		selected string
		matches  int
	}{
		{core.WebFind{Text: "in"}, `"0 In"`, 4},
		{core.WebFind{Text: "inv"}, `"0 Inv"`, 4},
		{core.WebFind{Text: "invoice"}, `"0 Invoice"`, 3},
		{core.WebFind{Text: "invoice"}, `"20 invoice"`, 3},
		{core.WebFind{Text: "invoice"}, `"29 INVOICE"`, 3},
		{core.WebFind{Text: "invoice"}, `"0 Invoice"`, 3},
		{core.WebFind{Text: "invoice", Backward: true}, `"29 INVOICE"`, 3},
		{core.WebFind{Text: "invoice", Backward: true}, `"20 invoice"`, 3},
		{core.WebFind{Text: "INVOICE", MatchCase: true}, `"29 INVOICE"`, 1},
	} {
		got := find(step.find)
		if got.err != nil || !got.found.Found {
			t.Fatalf("%+v answered %+v, want a match", step.find, got)
		}
		if s := selected(); s != step.selected {
			t.Errorf("%+v selected %s, want %s", step.find, s, step.selected)
		}
		// Windows and iOS do not count.
		want := core.WebFindResult{Found: true, Matches: step.matches}
		if target := nsgotest.Target(); target != "macos" && target != "linux" {
			want.Matches = 0
		}
		if got.found != want {
			t.Errorf("%+v answered %+v, want %+v", step.find, got.found, want)
		}
	}
	if got := find(core.WebFind{Text: "receipt"}); got.err != nil || got.found != (core.WebFindResult{}) {
		t.Errorf("a missing text answered %+v, want no match", got)
	}
	if got := find(core.WebFind{}); got.err != nil || got.found != (core.WebFindResult{}) {
		t.Errorf("the end of the search answered %+v", got)
	}
	t.Run("scrolls the match into sight", func(t *testing.T) {
		page.scope.Post(func() {
			page.source.Set(core.WebHTML(`<!doctype html><body style="margin:0"><p style="margin:0">upper</p><div style="height:2000px"></div><p style="margin:0">lower</p><div id="box" style="height:80px; overflow:auto; margin-top:20px"><div style="height:600px"></div><p style="margin:0">inside</p></div></body>`, ""))
		})
		page.loaded(t, app, `"upperlowerinside"`, false)
		evaluate := func(script string) string {
			t.Helper()
			type reply struct {
				json string
				err  error
			}
			replies := make(chan reply, 1)
			page.scope.Post(func() {
				page.ref.Evaluate(script, func(json string, err error) { replies <- reply{json, err} })
			})
			app.WaitUntil(10*time.Second, func() bool { return len(replies) > 0 })
			got := <-replies
			if got.err != nil {
				t.Fatal(got.err)
			}
			return got.json
		}
		visible := `(() => { const s = getSelection(); if (!s.rangeCount) return 0; const r = s.getRangeAt(0).getBoundingClientRect(); return r.top >= 0 && r.left >= 0 && r.bottom <= innerHeight && r.right <= innerWidth ? 1 : 0; })()`
		scrollY := func() string { return evaluate("Math.round(scrollY)") }
		findOK := func(text string) {
			t.Helper()
			if got := find(core.WebFind{Text: text}); got.err != nil || !got.found.Found {
				t.Fatalf("finding %q answered %+v, want a match", text, got)
			}
			if got := evaluate(visible); got != "1" {
				t.Errorf("after finding %q the selection is not in sight", text)
			}
		}
		evaluate("window.scrollTo(0, 0)")
		findOK("upper")
		if got := scrollY(); got != "0" {
			t.Errorf("finding an already visible match scrolled to %s, want 0", got)
		}
		findOK("lower")
		if got := scrollY(); got == "0" {
			t.Error("finding a match below the fold left the page at 0")
		}
		findOK("upper")
		findOK("inside")
		if got := evaluate(`(() => { const r = getSelection().getRangeAt(0).getBoundingClientRect(); const box = document.getElementById("box"); const b = box.getBoundingClientRect(); return r.top >= b.top && r.left >= b.left && r.bottom <= b.bottom && r.right <= b.right && box.scrollTop > 0 ? 1 : 0; })()`); got != "1" {
			t.Error("finding a match inside a scroll box did not scroll the box to show it")
		}
	})
}
