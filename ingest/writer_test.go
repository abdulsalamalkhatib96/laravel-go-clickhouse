package ingest

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestDrain(t *testing.T) {
	var n int
	w, e := New(2, 4, time.Millisecond, func(ctx context.Context, v []int) error { n += len(v); return nil })
	if e != nil {
		t.Fatal(e)
	}
	a, e := w.Submit(t.Context(), 1)
	if e != nil {
		t.Fatal(e)
	}
	select {
	case <-a:
	case <-time.After(time.Second):
		t.Fatal("no timed flush")
	}
	var wg sync.WaitGroup
	for i := range 80 {
		wg.Go(func() {
			a, e := w.Submit(t.Context(), i)
			if e != nil || <-a != nil {
				t.Error("lost item")
			}
		})
	}
	wg.Wait()
	if w.Close(t.Context()) != nil || n != 81 {
		t.Fatal(n)
	}
	if _, e := w.Submit(t.Context(), 0); e != ErrClosed {
		t.Fatal(e)
	}
}
func TestBackpressure(t *testing.T) {
	started := make(chan struct{})
	w, _ := New(1, 1, time.Hour, func(ctx context.Context, v []int) error { close(started); <-ctx.Done(); return ctx.Err() })
	a, _ := w.Submit(t.Context(), 1)
	<-started
	b, _ := w.Submit(t.Context(), 2)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, e := w.Submit(ctx, 3); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	if w.Close(ctx) == nil {
		t.Fatal("expected deadline")
	}
	for _, ack := range []<-chan error{a, b} {
		if !errors.Is(<-ack, context.Canceled) {
			t.Fatal("unexpected ack")
		}
	}
	if w.Close(t.Context()) != nil {
		t.Fatal("drain")
	}
}
