// Package shipper provides telemetry batching and gRPC shipping to the backend.
package shipper

import (
	"sync"
	"time"
)

// Batcher collects items of type T and flushes them either when the batch
// reaches maxSize or when the flush interval elapses, whichever comes first.
type Batcher[T any] struct {
	maxSize  int
	interval time.Duration
	flushFn  func([]T)
	items    []T
	mu       sync.Mutex
	ticker   *time.Ticker
	stopCh   chan struct{}
	stopped  bool
}

// NewBatcher creates a new Batcher that calls flushFn whenever the batch
// reaches maxSize items or every interval, whichever comes first.
// The ticker goroutine starts immediately.
func NewBatcher[T any](maxSize int, interval time.Duration, flushFn func([]T)) *Batcher[T] {
	b := &Batcher[T]{
		maxSize:  maxSize,
		interval: interval,
		flushFn:  flushFn,
		items:    make([]T, 0, maxSize),
		ticker:   time.NewTicker(interval),
		stopCh:   make(chan struct{}),
	}
	go b.run()
	return b
}

// run is the background goroutine that flushes on every tick.
func (b *Batcher[T]) run() {
	for {
		select {
		case <-b.ticker.C:
			b.flush()
		case <-b.stopCh:
			return
		}
	}
}

// Add appends an item to the batch. If the batch reaches maxSize, it is
// flushed immediately.
func (b *Batcher[T]) Add(item T) {
	b.mu.Lock()
	b.items = append(b.items, item)
	if len(b.items) >= b.maxSize {
		batch := b.items
		b.items = make([]T, 0, b.maxSize)
		b.mu.Unlock()
		b.flushFn(batch)
		return
	}
	b.mu.Unlock()
}

// flush takes all buffered items under lock and calls flushFn with them.
// If there are no items, flush is a no-op.
func (b *Batcher[T]) flush() {
	b.mu.Lock()
	if len(b.items) == 0 {
		b.mu.Unlock()
		return
	}
	batch := b.items
	b.items = make([]T, 0, b.maxSize)
	b.mu.Unlock()
	b.flushFn(batch)
}

// Stop stops the ticker goroutine and flushes any remaining items.
// It is safe to call Stop multiple times; subsequent calls are no-ops.
func (b *Batcher[T]) Stop() {
	b.mu.Lock()
	if b.stopped {
		b.mu.Unlock()
		return
	}
	b.stopped = true
	b.mu.Unlock()

	b.ticker.Stop()
	close(b.stopCh)
	b.flush()
}
