package simpleratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestAllowConcurrent(t *testing.T) {
	l := NewLimiter(5, 10) // use whatever your constructor is called
	var allowed atomic.Int64
	var wg sync.WaitGroup

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Allow() {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Errorf("allowed %d requests, want 10", got)
	}
}
