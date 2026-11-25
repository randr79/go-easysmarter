package misc

import (
	"sync"
	"testing"
)

func TestSyncMapReplaceAllConcurrentAccess(t *testing.T) {
	values := NewSyncMap(map[int]int{1: 1})
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(2)
		go func(value int) {
			defer workers.Done()
			values.Set(value, value)
		}(i)
		go func(value int) {
			defer workers.Done()
			values.ReplaceAll(map[int]int{value: value})
		}(i)
	}
	workers.Wait()
	_ = values.Items()
}
