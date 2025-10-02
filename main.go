package main

import (
	"fmt"
	"sync"
	"time"
)

// Node represents a node in the doubly linked list.
type Node struct {
	key   string      // Key of the cache entry
	value interface{} // Value of the cache entry
	prev  *Node       // Previous node
	next  *Node       // Next node
}

// LRUCache implements a thread-safe Least Recently Used (LRU) cache.
type LRUCache struct {
	capacity int              // Maximum number of entries
	size     int              // Current number of entries
	cache    map[string]*Node // Hash map for O(1) access
	head     *Node            // Head of the doubly linked list (most recent)
	tail     *Node            // Tail of the doubly linked list (least recent)
	mu       sync.RWMutex     // Mutex for thread safety
}

// NewLRUCache creates a new LRU cache with the given capacity.
func NewLRUCache(capacity int) *LRUCache {
	if capacity <= 0 {
		panic("capacity must be positive")
	}
	cache := &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*Node),
		head:     &Node{},
		tail:     &Node{},
	}
	cache.init()
	return cache
}

// init initializes the sentinel nodes.
func (c *LRUCache) init() {
	c.head.next = c.tail
	c.tail.prev = c.head
}

// Get retrieves the value for the given key if it exists, and moves it to the front (most recent).
func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	node, exists := c.cache[key]
	c.mu.RUnlock()
	if !exists {
		return nil, false
	}

	c.mu.Lock()
	c.moveToFront(node)
	c.mu.Unlock()

	return node.value, true
}

// Put inserts or updates the value for the given key, and evicts the least recently used if over capacity.
func (c *LRUCache) Put(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node, exists := c.cache[key]; exists {
		node.value = value
		c.moveToFront(node)
		return
	}

	newNode := &Node{key: key, value: value}
	c.addToFront(newNode)
	c.cache[key] = newNode
	c.size++

	if c.size > c.capacity {
		evicted := c.removeTail()
		delete(c.cache, evicted.key)
		c.size--
	}
}

// moveToFront moves the given node to the front of the list.
func (c *LRUCache) moveToFront(node *Node) {
	c.removeNode(node)
	c.addToFront(node)
}

// addToFront adds the node to the front of the list.
func (c *LRUCache) addToFront(node *Node) {
	node.next = c.head.next
	node.prev = c.head
	c.head.next.prev = node
	c.head.next = node
}

// removeNode removes the node from the list.
func (c *LRUCache) removeNode(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

// removeTail removes and returns the tail node (least recent, excluding sentinel).
func (c *LRUCache) removeTail() *Node {
	node := c.tail.prev
	c.removeNode(node)
	return node
}

// benchmarkLRU performs a benchmark test on the LRU cache.
func benchmarkLRU(cache *LRUCache, iterations int, prefix string) {
	start := time.Now()
	for i := 0; i < iterations; i++ {
		key := fmt.Sprintf("%s%d", prefix, i)
		cache.Put(key, i)
	}
	elapsed := time.Since(start)
	fmt.Printf("Put %d items: %v\n", iterations, elapsed)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		key := fmt.Sprintf("%s%d", prefix, i)
		cache.Get(key)
	}
	elapsed = time.Since(start)
	fmt.Printf("Get %d items: %v\n", iterations, elapsed)
}

func main() {
	// Create a new LRU cache with capacity 100
	cache := NewLRUCache(100)

	// Example usage
	cache.Put("key1", "value1")
	cache.Put("key2", 42)
	cache.Put("key3", true)

	if val, ok := cache.Get("key1"); ok {
		fmt.Printf("key1: %v\n", val)
	}
	if val, ok := cache.Get("key2"); ok {
		fmt.Printf("key2: %v\n", val)
	}
	if val, ok := cache.Get("key3"); ok {
		fmt.Printf("key3: %v\n", val)
	}
	if _, ok := cache.Get("key4"); !ok {
		fmt.Println("key4: not found")
	}

	// Run benchmark
	fmt.Println("\nBenchmarking LRU Cache:")
	benchmarkLRU(cache, 1000, "test")
}
