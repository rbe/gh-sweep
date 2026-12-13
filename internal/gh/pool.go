package gh

import (
	"sync"

	"github.com/rbe/gh-sweep/internal/project"
)

// ScanWorkers is the number of repositories that a scan reads at the same
// time: the preference scan_workers.
func ScanWorkers() int { return project.Prefs().ScanWorkers }

// DeleteWorkers is the number of deletes that run at the same time: the
// preference delete_workers.
func DeleteWorkers() int { return project.Prefs().DeleteWorkers }

// ForEach calls fn for each index from 0 to n-1 with at most workers calls
// at the same time, and returns when every call has returned. A caller that
// needs an ordered result writes the result of fn to slot i of a slice.
func ForEach(n, workers int, fn func(i int)) {
	if workers > n {
		workers = n
	}
	if workers < 1 {
		return
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				fn(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
}
