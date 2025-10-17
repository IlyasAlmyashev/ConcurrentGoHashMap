package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestSimpleHash(t *testing.T) {
	helloHash := SimpleHash("hello")
	worldHash := SimpleHash("world")
	helloHash1 := SimpleHash("hello")
	if helloHash == worldHash {
		t.Fatalf("expected hash to be different, got %d", helloHash)
	}
	if helloHash != helloHash1 {
		t.Fatalf("expected hash to be the same, got %d, %d", helloHash, helloHash1)
	}
	if helloHash != 99162322 {
		t.Fatalf("expected hash to be 99162322, got %d", helloHash)
	}
}

func TestBasicOperations(t *testing.T) {
	m := NewConcurrentHashMap[string]()

	m.Put("foo", "42")
	if v, ok := m.Get("foo"); !ok || v != "42" {
		t.Fatalf("expected foo=42, got %v, ok=%v", v, ok)
	}

	m.Delete("foo")
	if _, ok := m.Get("foo"); ok {
		t.Fatalf("expected foo to be deleted")
	}
}

func TestConcurrentWriters(t *testing.T) {
	m := NewConcurrentHashMap[string]()
	var wg sync.WaitGroup

	const workers = 10
	const ops = 1000

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < ops; j++ {
				key := fmt.Sprintf("k-%d-%d", id, j)
				m.Put(key, strconv.Itoa(j))
			}
		}(i)
	}
	wg.Wait()

	if m.Size() != uint32(workers*ops) {
		t.Errorf("expected %d keys, got %d", workers*ops, m.Size())
	}
	for i := 0; i < workers; i++ {
		for j := 0; j < ops; j++ {
			key := fmt.Sprintf("k-%d-%d", i, j)
			if v, ok := m.Get(key); !ok || v != strconv.Itoa(j) {
				t.Errorf("expected key %s to be present", key)
			}
		}
	}
}

func TestConcurrentReadersWriters(t *testing.T) {
	m := NewConcurrentHashMap[string]()
	var wg sync.WaitGroup
	rand.Seed(time.Now().UnixNano())

	const goroutines = 10
	const ops = 1000
	const interval = 100

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < ops; j++ {
				key := fmt.Sprintf("key-%d", rand.Intn(interval))
				if rand.Intn(2) == 0 {
					m.Put(key, strconv.Itoa(id*1000+j))
				} else {
					m.Get(key)
				}
			}
		}(i)
	}
	wg.Wait()
}

// --- Benchmarks ---

func BenchmarkConcurrentMapSet(b *testing.B) {
	m := NewConcurrentHashMap[string]()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("k-%d", i)
			m.Put(key, strconv.Itoa(i))
			i++
		}
	})
}

func BenchmarkConcurrentMapGet(b *testing.B) {
	m := NewConcurrentHashMap[string]()
	// prefill
	for i := 0; i < 10_000; i++ {
		m.Put(fmt.Sprintf("k-%d", i), strconv.Itoa(i))
	}
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		for pb.Next() {
			key := fmt.Sprintf("k-%d", r.Intn(10_000))
			m.Get(key)
		}
	})
}
