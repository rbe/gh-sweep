// id: ADR-0001

package gh

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestForEachRunsEachIndexOnceWithBoundedWorkers(t *testing.T) {
	var running, peak int32
	seen := make([]int32, 20)
	ForEach(len(seen), 3, func(i int) {
		now := atomic.AddInt32(&running, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if now <= p || atomic.CompareAndSwapInt32(&peak, p, now) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		atomic.AddInt32(&seen[i], 1)
		atomic.AddInt32(&running, -1)
	})
	for i, n := range seen {
		if n != 1 {
			t.Fatalf("index %d ran %d times", i, n)
		}
	}
	if peak > 3 {
		t.Fatalf("peak %d workers", peak)
	}
}
