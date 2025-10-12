package main

import (
	"sync"
)

type ConcurrentHashMap[V any] struct {
	capacity uint32
	nodes    []*node[V]
	mutexes  []sync.Mutex
}

type node[V any] struct {
	key   string
	value V
	next  *node[V]
}

func NewConcurrentHashMap[V any]() *ConcurrentHashMap[V] {
	return NewConcurrentHashMapWithCapacity[V](16)
}

func NewConcurrentHashMapWithCapacity[V any](capacity uint32) *ConcurrentHashMap[V] {
	return &ConcurrentHashMap[V]{
		capacity: capacity,
		nodes:    make([]*node[V], capacity),
		mutexes:  make([]sync.Mutex, capacity),
	}
}

// TODO add growing and shrinking map algoritm
func (c *ConcurrentHashMap[V]) Put(key string, value V) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	c.mutexes[i].Lock()
	defer c.mutexes[i].Unlock()

	if c.nodes[i] == nil {
		c.nodes[i] = &node[V]{key, value, nil}
		return
	}
	lookupAndPut(key, value, c.nodes[i])
}

func lookupAndPut[V any](key string, value V, n *node[V]) {
	for ; n != nil; n = n.next {
		if n.key == key {
			n.value = value
			return
		}
		if n.next == nil {
			n.next = &node[V]{key, value, nil}
			return
		}
	}
}

// TODO Lock buckets on read for now, implement atomic ops later
func (c *ConcurrentHashMap[V]) Get(key string) (V, bool) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	c.mutexes[i].Lock()
	defer c.mutexes[i].Unlock()
	n, ok := nodeLookup(c.nodes[i], key)

	if ok {
		return n.value, true
	}
	var zero V
	return zero, false
}

func nodeLookup[V any](n *node[V], key string) (*node[V], bool) {
	for ; n != nil; n = n.next {
		if n.key == key {
			return n, true
		}
	}
	return nil, false
}

func (c *ConcurrentHashMap[V]) Delete(key string) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	prev, ok := prevNodeLookup(c.nodes[i], key)
	c.mutexes[i].Lock()
	defer c.mutexes[i].Unlock()

	if !ok {
		return
	}
	if prev == nil {
		c.nodes[i] = c.nodes[i].next
	} else {
		prev.next = prev.next.next
	}
}

func prevNodeLookup[V any](n *node[V], key string) (*node[V], bool) {
	var prev *node[V]
	for ; n != nil; n = n.next {
		if n.key == key {
			return prev, true
		}
		prev = n
	}
	return nil, false
}

func SimpleHash(s string) uint32 {
	var hash uint32 = 0
	for _, c := range s {
		hash = hash*31 + uint32(c)
	}
	return hash
}

func (c *ConcurrentHashMap[V]) Size() uint32 {
	var count uint32

	for _, n := range c.nodes {
		count = nodeCount(n, count)
	}

	return count
}

func nodeCount[V any](n *node[V], count uint32) uint32 {
	for ; n != nil; n = n.next {
		count++
	}
	return count
}
