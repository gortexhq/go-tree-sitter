// Package pointer gives a Go value a C pointer that can cross cgo and be turned
// back into the value on the other side.
//
// It has the API and the behaviour of github.com/mattn/go-pointer, which guards
// one map with one lock. Every parse saves and restores a value through that
// lock, so parsers running in parallel queue on it. Here the store is split into
// shards, each with its own lock, chosen by the pointer's address.
//
// It derives from go-pointer, whose MIT license is in the LICENSE file next to
// this one. Our changes are under the license of this repository.
package pointer

// #include <stdlib.h>
import "C"

import (
	"sync"
	"unsafe"
)

const numShards = 64

type shard struct {
	mu    sync.Mutex
	store map[unsafe.Pointer]any
}

var shards [numShards]shard

func init() {
	for i := range shards {
		shards[i].store = make(map[unsafe.Pointer]any)
	}
}

// shardFor picks a shard from the pointer's address. C.malloc results are at
// least 8-byte aligned, so the low 3 bits are dropped before the modulus.
func shardFor(ptr unsafe.Pointer) *shard {
	return &shards[(uintptr(ptr)>>3)%numShards]
}

// Save stores v and returns a unique C pointer that Restore turns back into v.
// It returns nil when v is nil.
func Save(v any) unsafe.Pointer {
	if v == nil {
		return nil
	}

	// A one-byte allocation gives a unique, valid C pointer to use as the key.
	// C code never reads the byte, it only passes the pointer back.
	ptr := unsafe.Pointer(C.malloc(C.size_t(1)))
	if ptr == nil {
		panic("pointer: malloc returned nil")
	}

	s := shardFor(ptr)
	s.mu.Lock()
	s.store[ptr] = v
	s.mu.Unlock()
	return ptr
}

// Restore returns the value saved under ptr, or nil when ptr is nil or has been
// passed to Unref.
func Restore(ptr unsafe.Pointer) any {
	if ptr == nil {
		return nil
	}
	s := shardFor(ptr)
	s.mu.Lock()
	v := s.store[ptr]
	s.mu.Unlock()
	return v
}

// Unref drops the value saved under ptr and frees the pointer. It does nothing
// when ptr is nil. Call it once for each Save.
func Unref(ptr unsafe.Pointer) {
	if ptr == nil {
		return
	}
	s := shardFor(ptr)
	s.mu.Lock()
	delete(s.store, ptr)
	s.mu.Unlock()
	C.free(ptr)
}

// Len reports how many values are saved and not yet released. Tests use it to
// find leaks.
func Len() (n int) {
	for i := range shards {
		shards[i].mu.Lock()
		n += len(shards[i].store)
		shards[i].mu.Unlock()
	}
	return n
}
