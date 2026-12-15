// Package ingest groups immutable values into bounded, acknowledged batches.
package ingest

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrClosed = errors.New("ingest writer stopped")

type item[T any] struct {
	value T
	ack   chan error
}
type Writer[T any] struct {
	mu         sync.Mutex
	sending    sync.WaitGroup
	queue      chan item[T]
	stop, done chan struct{}
	cancel     context.CancelFunc
}

func New[T any](capacity, size int, interval time.Duration, flush func(context.Context, []T) error) (*Writer[T], error) {
	if capacity < 1 || size < 1 || interval <= 0 || flush == nil {
		return nil, errors.New("invalid writer configuration")
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &Writer[T]{queue: make(chan item[T], capacity), stop: make(chan struct{}), done: make(chan struct{}), cancel: cancel}
	go w.run(ctx, size, interval, flush)
	return w, nil
}

// Submit blocks for capacity. Once accepted, read the receipt even if ctx expires.
func (w *Writer[T]) Submit(ctx context.Context, v T) (<-chan error, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	w.mu.Lock()
	select {
	case <-w.stop:
		w.mu.Unlock()
		return nil, ErrClosed
	default:
	}
	w.sending.Add(1)
	w.mu.Unlock()
	defer w.sending.Done()
	a := make(chan error, 1)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-w.stop:
		return nil, ErrClosed
	case w.queue <- item[T]{v, a}:
		return a, nil
	}
}

// Close drains accepted values until ctx expires. Flush must respect cancellation.
func (w *Writer[T]) Close(ctx context.Context) error {
	w.mu.Lock()
	select {
	case <-w.stop:
	default:
		close(w.stop)
		go func() { w.sending.Wait(); close(w.queue) }()
	}
	w.mu.Unlock()
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		w.cancel()
		return ctx.Err()
	}
}
func (w *Writer[T]) run(ctx context.Context, size int, interval time.Duration, flush func(context.Context, []T) error) {
	defer close(w.done)
	defer w.cancel()
	timer := time.NewTimer(interval)
	timer.Stop()
	defer timer.Stop()
	values := make([]T, 0, size)
	acks := make([]chan error, 0, size)
	send := func() {
		if len(values) == 0 {
			return
		}
		timer.Stop()
		e := ctx.Err()
		if e == nil {
			e = flush(ctx, values)
		}
		for _, a := range acks {
			a <- e
			close(a)
		}
		clear(acks)
		clear(values)
		values = values[:0]
		acks = acks[:0]
	}
	for {
		select {
		case i, ok := <-w.queue:
			if !ok {
				send()
				return
			}
			if len(values) == 0 {
				timer.Reset(interval)
			}
			values = append(values, i.value)
			acks = append(acks, i.ack)
			if len(values) == size {
				send()
			}
		case <-timer.C:
			send()
		}
	}
}
