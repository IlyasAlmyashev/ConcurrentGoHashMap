package main

import (
	"sync"
)

type ConcurrentHashMap struct {
	capacity uint32
	nodes    []*node
	mutexes  []sync.Mutex
}

type node struct {
	key   string
	value interface{}
	next  *node
}

func NewConcurrentHashMap() *ConcurrentHashMap {
	return NewConcurrentHashMapWithCapacity(16)
}

func NewConcurrentHashMapWithCapacity(capacity uint32) *ConcurrentHashMap {
	return &ConcurrentHashMap{
		capacity: capacity,
		nodes:    make([]*node, capacity),
		mutexes:  make([]sync.Mutex, capacity),
	}
}

// TODO add growing and shrinking map algoritm
// TODO change empty interfaces to generics
func (c *ConcurrentHashMap) Put(key string, value interface{}) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	c.mutexes[i].Lock()
	defer c.mutexes[i].Unlock()

	if c.nodes[i] == nil {
		c.nodes[i] = &node{key, value, nil}
		return
	}
	lookupAndPut(key, value, c.nodes[i])
}

func lookupAndPut(key string, value interface{}, n *node) {
	for ; n != nil; n = n.next {
		if n.key == key {
			n.value = value
			return
		}
		if n.next == nil {
			n.next = &node{key, value, nil}
			return
		}
	}
}

func (c *ConcurrentHashMap) Get(key string) (interface{}, bool) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	n, ok := nodeLookup(c.nodes[i], key)

	if ok {
		return n.value, true
	}

	return "", false
}

func nodeLookup(n *node, key string) (*node, bool) {
	for ; n != nil; n = n.next {
		if n.key == key {
			return n, true
		}
	}
	return nil, false
}

func (c *ConcurrentHashMap) Delete(key string) {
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

func prevNodeLookup(n *node, key string) (*node, bool) {
	var prev *node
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

func (c *ConcurrentHashMap) Size() uint32 {
	var count uint32

	for _, n := range c.nodes {
		count = nodeCount(n, count)
	}

	return count
}

func nodeCount(n *node, count uint32) uint32 {
	for ; n != nil; n = n.next {
		count++
	}
	return count
}
