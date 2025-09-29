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
	s := SimpleHash("hello")
	if s != 99162322 {
		t.Fatalf("expected hash to be 99162322, got %d", s)
	}
}

func TestBasicOperations(t *testing.T) {
	m := NewConcurrentHashMap()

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
	m := NewConcurrentHashMap()
	var wg sync.WaitGroup

	const workers = 5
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

	// quick sanity check: last written keys should exist
	key := fmt.Sprintf("k-%d-%d", workers-1, ops-1)
	if _, ok := m.Get(key); !ok {
		t.Errorf("expected key %s to be present", key)
	}
}

func TestConcurrentReadersWriters(t *testing.T) {
	m := NewConcurrentHashMap()
	var wg sync.WaitGroup
	rand.Seed(time.Now().UnixNano())

	const goroutines = 10
	const ops = 1000

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < ops; j++ {
				key := fmt.Sprintf("key-%d", rand.Intn(100))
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
	m := NewConcurrentHashMap()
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
	m := NewConcurrentHashMap()
	// prefill
	for i := 0; i < 1_000_0; i++ {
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
