package main

import (
	"sync"
)

type ConcurrentHashMap[V any] struct {
	currentHashTable *hashTable[V]
	newHashTable     *hashTable[V]
	loadFactor       float64
	rehashMutex      sync.Mutex
}

type hashTable[V any] struct {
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
		currentHashTable: &hashTable[V]{
			capacity: capacity,
			nodes:    make([]*node[V], capacity),
			mutexes:  make([]sync.Mutex, capacity),
		},
		loadFactor:  0.8,
		rehashMutex: sync.Mutex{},
	}
}

func (c *ConcurrentHashMap[V]) Put(key string, value V) {
	c.rehashMutex.Lock()
	defer c.rehashMutex.Unlock()
	putInHashTable[V](key, value, c.currentHashTable)

	if c.newHashTable != nil {
		putInHashTable[V](key, value, c.newHashTable)
	}

	if c.Size() > uint32(c.loadFactor*float64(c.currentHashTable.capacity)) &&
		c.newHashTable == nil {
		c.rehash()
	}
}

func putInHashTable[V any](key string, value V, t *hashTable[V]) {
	hash := SimpleHash(key)
	i := hash % t.capacity
	t.mutexes[i].Lock()
	defer t.mutexes[i].Unlock()

	if t.nodes[i] == nil {
		t.nodes[i] = &node[V]{key, value, nil}
		return
	}
	lookupAndPut(key, value, t.nodes[i])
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
	i := hash % c.currentHashTable.capacity
	c.currentHashTable.mutexes[i].Lock()
	defer c.currentHashTable.mutexes[i].Unlock()
	n, ok := nodeLookup(c.currentHashTable.nodes[i], key)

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
	deleteInHashTable(key, c.currentHashTable)
	if c.newHashTable != nil {
		//race condition possible here?
		deleteInHashTable[V](key, c.newHashTable)
	}
}

func deleteInHashTable[V any](key string, t *hashTable[V]) {
	hash := SimpleHash(key)
	i := hash % t.capacity
	prev, ok := prevNodeLookup(t.nodes[i], key)
	t.mutexes[i].Lock()
	defer t.mutexes[i].Unlock()

	if !ok {
		return
	}
	if prev == nil {
		t.nodes[i] = t.nodes[i].next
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

	for _, n := range c.currentHashTable.nodes {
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

func (c *ConcurrentHashMap[V]) rehash() {
	//c.rehashMutex.Lock()
	//defer c.rehashMutex.Unlock()

	// Double-check that another goroutine hasn't already started rehashing
	//if c.Size() <= uint32(c.loadFactor*float64(c.currentHashTable.capacity)) || c.newHashTable != nil {
	//	return
	//}

	newCapacity := c.currentHashTable.capacity * 2
	c.newHashTable = &hashTable[V]{
		capacity: newCapacity,
		nodes:    make([]*node[V], newCapacity),
		mutexes:  make([]sync.Mutex, newCapacity),
	}

	for _, n := range c.currentHashTable.nodes {
		for ; n != nil; n = n.next {
			putInHashTable(n.key, n.value, c.newHashTable)
		}
	}

	c.currentHashTable = c.newHashTable
	c.newHashTable = nil
}
