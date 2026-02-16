package shipper

import (
	"sync"
	"testing"
	"time"
)

func TestBatcherFlushesOnSize(t *testing.T) {
	var (
		mu      sync.Mutex
		batches [][]int
	)
	flushFn := func(batch []int) {
		mu.Lock()
		defer mu.Unlock()
		batches = append(batches, batch)
	}

	b := NewBatcher[int](3, 10*time.Second, flushFn)
	defer b.Stop()

	b.Add(1)
	b.Add(2)
	b.Add(3)

	// The flush should have happened synchronously on the third Add.
	mu.Lock()
	defer mu.Unlock()

	if len(batches) != 1 {
		t.Fatalf("expected 1 flush, got %d", len(batches))
	}
	if len(batches[0]) != 3 {
		t.Fatalf("expected batch of 3, got %d", len(batches[0]))
	}
	for i, v := range batches[0] {
		if v != i+1 {
			t.Errorf("batch[%d] = %d, want %d", i, v, i+1)
		}
	}
}

func TestBatcherFlushesOnInterval(t *testing.T) {
	var (
		mu      sync.Mutex
		batches [][]string
	)
	flushFn := func(batch []string) {
		mu.Lock()
		defer mu.Unlock()
		batches = append(batches, batch)
	}

	b := NewBatcher[string](100, 100*time.Millisecond, flushFn)
	defer b.Stop()

	b.Add("hello")

	// Wait for the interval-based flush to fire.
	time.Sleep(250 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(batches) == 0 {
		t.Fatal("expected at least 1 flush after interval, got 0")
	}
	if len(batches[0]) != 1 {
		t.Fatalf("expected batch of 1, got %d", len(batches[0]))
	}
	if batches[0][0] != "hello" {
		t.Errorf("batch[0][0] = %q, want %q", batches[0][0], "hello")
	}
}
