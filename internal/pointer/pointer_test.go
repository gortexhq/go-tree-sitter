package pointer

import (
	"sync"
	"testing"
)

func TestSaveRestoreUnref(t *testing.T) {
	value := new(int)
	ptr := Save(value)
	if ptr == nil {
		t.Fatal("Save returned nil")
	}
	if got := Restore(ptr); got != value {
		t.Fatalf("Restore = %v, want %v", got, value)
	}
	// Unref frees ptr, so look in the shard it was in without using it again.
	s := shardFor(ptr)
	Unref(ptr)
	s.mu.Lock()
	_, kept := s.store[ptr]
	s.mu.Unlock()
	if kept {
		t.Fatal("Unref kept the value")
	}
}

func TestNil(t *testing.T) {
	if ptr := Save(nil); ptr != nil {
		t.Fatalf("Save(nil) = %v, want nil", ptr)
	}
	if v := Restore(nil); v != nil {
		t.Fatalf("Restore(nil) = %v, want nil", v)
	}
	Unref(nil)
}

func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for worker := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 1000 {
				want := [2]int{worker, i}
				ptr := Save(want)
				if got := Restore(ptr); got != want {
					t.Errorf("Restore = %v, want %v", got, want)
				}
				Unref(ptr)
			}
		}()
	}
	wg.Wait()

	for i := range shards {
		shards[i].mu.Lock()
		n := len(shards[i].store)
		shards[i].mu.Unlock()
		if n != 0 {
			t.Errorf("shard %d still holds %d values", i, n)
		}
	}
}
