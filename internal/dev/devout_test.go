//go:build nsgodev

package dev

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A failed post keeps its messages, including an automation answer, and retries them in order. The first failure is logged once.
func TestDevOutRetriesAFailedPostInOrderAndLogsOnce(t *testing.T) {
	logged := captureLog(t)
	var (
		mu       sync.Mutex
		lines    []string
		attempts atomic.Int32
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_nsgo/devtools/out" {
			return
		}
		if attempts.Add(1) <= 2 {
			http.Error(w, "server away", http.StatusServiceUnavailable)
			return
		}
		sc := bufio.NewScanner(r.Body)
		mu.Lock()
		defer mu.Unlock()
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
	}))
	defer server.Close()

	out := &devOut{server: server.URL, wake: make(chan struct{}, 1), hurry: make(chan struct{}, 1)}
	go out.run()
	out.send(devMessage{Type: "commit", Data: 1})
	out.sendNow(devMessage{Type: "automation", Data: json.RawMessage(`{"id":7}`)})

	var got []string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		mu.Lock()
		got = append([]string(nil), lines...)
		mu.Unlock()
		if len(got) >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(got) != 2 || !strings.Contains(got[0], `"type":"commit"`) || !strings.Contains(got[1], `"type":"automation"`) {
		t.Fatalf("posts received %q, want the commit then the automation answer once", got)
	}
	if n := strings.Count(logged(), "sending DevTools messages failed"); n != 1 {
		t.Fatalf("logged the failure %d times, want 1:\n%s", n, logged())
	}
}

// Queued commits are bounded while an automation answer is always kept.
func TestDevOutBoundsQueuedMessagesAndKeepsAnswers(t *testing.T) {
	out := &devOut{wake: make(chan struct{}, 1), hurry: make(chan struct{}, 1)}
	msg := devMessage{Type: "commit", Data: strings.Repeat("x", 4096)}
	for range maxDevOutPending/4096 + 10 {
		out.send(msg)
	}
	if out.pending.Len() > maxDevOutPending {
		t.Fatalf("pending holds %d bytes, over the %d limit", out.pending.Len(), maxDevOutPending)
	}
	out.sendNow(devMessage{Type: "automation", Data: json.RawMessage(`{"id":7}`)})
	if !bytes.Contains(out.pending.Bytes(), []byte(`"type":"automation"`)) {
		t.Fatal("the automation answer was not queued past the limit")
	}
}
