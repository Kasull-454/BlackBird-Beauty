//go:build ignore

package main

import (
	"os"
	"runtime/debug"
	"sync"
	"testing"
	"time"
)

// TestGenerate writes the theme into the user's icons folder, with the
// user's settings, as Genera tutto does: only with $GENERATE.
func TestGenerate(t *testing.T) {
	if os.Getenv("GENERATE") == "" {
		t.Skip("GENERATE not set")
	}
	debug.SetMemoryLimit(768 << 20)
	var mu sync.Mutex
	var pending []func()
	a := newApp()
	a.post = func(fn func()) { mu.Lock(); pending = append(pending, fn); mu.Unlock() }
	drain := func() {
		mu.Lock()
		fns := pending
		pending = nil
		mu.Unlock()
		for _, fn := range fns {
			fn()
		}
	}
	a.scan()
	for deadline := time.Now().Add(5 * time.Minute); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		drain()
		if !a.loading && len(a.items) > 0 && int(a.loaded.Load()) >= len(a.items) {
			break
		}
	}
	t.Logf("%d apps, into %s", len(a.items), a.st.OutDir)
	a.generate(nil)
	for a.exporting.Load() {
		time.Sleep(100 * time.Millisecond)
		drain()
	}
	drain()
	t.Log(a.toast)
}
