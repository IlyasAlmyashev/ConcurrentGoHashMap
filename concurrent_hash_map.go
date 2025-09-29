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
	value string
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

func (c *ConcurrentHashMap) Put(key string, value string) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	c.mutexes[i].Lock()
	defer c.mutexes[i].Unlock()

	if c.nodes[i] == nil {
		c.nodes[i] = &node{key, value, nil}
	} else {
		lookupAndPut(key, value, c.nodes[i])
	}
}

func lookupAndPut(key string, value string, n *node) {
	if n.key == key {
		n.value = value
	} else if n.next == nil {
		n.next = &node{key, value, nil}
	} else {
		lookupAndPut(key, value, n.next)
	}
}

func (c *ConcurrentHashMap) Get(key string) (string, bool) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	n, ok := nodeLookup(c.nodes[i], key)

	if ok {
		return n.value, true
	}

	return "", false
}

func nodeLookup(n *node, key string) (*node, bool) {
	if n == nil {
		return nil, false
	}
	if n.key == key {
		return n, true
	}
	return nodeLookup(n.next, key)
}

func (c *ConcurrentHashMap) Delete(key string) {
	hash := SimpleHash(key)
	i := hash % c.capacity
	prev, ok := prevNodeLookup(c.nodes[i], nil, key)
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

func prevNodeLookup(n *node, prev *node, key string) (*node, bool) {
	if n == nil {
		return nil, false
	}
	if n.key == key {
		return prev, true
	}
	return prevNodeLookup(n.next, n, key)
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
		nodeCount(n, count)
	}

	return count
}

func nodeCount(n *node, count uint32) uint32 {
	if n == nil {
		return count
	}
	count++
	if n.next != nil {
		nodeCount(n, count)
	}
	return count
}
