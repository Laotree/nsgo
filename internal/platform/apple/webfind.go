//go:build darwin

package apple

import (
	"errors"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Find selects a match of find in the page and calls done once with what it found. WebKit's public API tells only whether there is a match; findMarked counts them too where it may. Call it on the main thread.
func (w *Web) Find(find driver.WebFind, done func(driver.WebFindResult, error)) {
	switch {
	case w.web == 0:
		done(driver.WebFindResult{}, errors.New("apple: the web view has no page"))
		return
	case find.Text == "":
		w.endFind()
		done(driver.WebFindResult{}, nil)
		return
	case w.findMarked(find, done):
		return
	}
	w.findPublic(find, done)
}

// findPublic is Find through WebKit's public API, which selects the match without marking the others.
func (w *Web) findPublic(find driver.WebFind, done func(driver.WebFindResult, error)) {
	const method = "findString:withConfiguration:completionHandler:"
	if !responds(w.web, method) {
		done(driver.WebFindResult{}, errors.New(driver.NoWebFind))
		return
	}
	options := objc.ID(Class("WKFindConfiguration")).Send(sel("new"))
	defer options.Send(sel("release"))
	options.Send(sel("setBackwards:"), find.Backward)
	options.Send(sel("setCaseSensitive:"), find.MatchCase)
	options.Send(sel("setWraps:"), true)
	answer := objcblock.New(func(_ objc.Block, result objc.ID) {
		found := result != 0 && objc.Send[bool](result, sel("matchFound"))
		if !found {
			done(driver.WebFindResult{}, nil)
			return
		}
		doneAfterScroll := objcblock.New(func(_ objc.Block, _, _ objc.ID) {
			done(driver.WebFindResult{Found: true}, nil)
		})
		defer doneAfterScroll.Release()
		w.web.Send(sel("evaluateJavaScript:completionHandler:"), NSString(findScrollScript), doneAfterScroll)
	})
	defer answer.Release()
	w.web.Send(sel(method), NSString(find.Text), options, answer)
}

// findScrollScript scrolls the page and its scrollable boxes so the selected match is in sight.
// WebKit scrolls a match on macOS itself, but not on iOS.
const findScrollScript = `(() => {
  const selection = getSelection();
  if (!selection || !selection.rangeCount) return;
  const range = selection.getRangeAt(0);
  let node = range.startContainer;
  if (node && node.nodeType !== 1) node = node.parentElement;
  for (let box = node; box && box !== document.body && box !== document.documentElement; box = box.parentElement) {
    const style = getComputedStyle(box);
    const scrollsY = /^(auto|scroll)$/.test(style.overflowY);
    const scrollsX = /^(auto|scroll)$/.test(style.overflowX);
    if (!scrollsY && !scrollsX) continue;
    const rect = range.getBoundingClientRect();
    const bounds = box.getBoundingClientRect();
    if (scrollsY) {
      if (rect.top < bounds.top) box.scrollTop += rect.top - bounds.top;
      else if (rect.bottom > bounds.bottom) box.scrollTop += rect.bottom - bounds.bottom;
    }
    if (scrollsX) {
      if (rect.left < bounds.left) box.scrollLeft += rect.left - bounds.left;
      else if (rect.right > bounds.right) box.scrollLeft += rect.right - bounds.right;
    }
  }
  const rect = range.getBoundingClientRect();
  let dx = 0, dy = 0;
  if (rect.top < 0) dy = rect.top;
  else if (rect.bottom > innerHeight) dy = rect.bottom - innerHeight;
  if (rect.left < 0) dx = rect.left;
  else if (rect.right > innerWidth) dx = rect.right - innerWidth;
  if (dx || dy) window.scrollBy(dx, dy);
})()`
