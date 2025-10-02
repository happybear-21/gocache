# LRU Cache Implementation in Go

## Overview
This project provides a thread-safe Least Recently Used (LRU) cache implementation in Go, contained within a single file (`main.go`). The cache is designed using only standard Go libraries, adhering to industry-standard practices for performance and reliability. It uses a combination of a doubly linked list and a hash map to achieve **O(1)** time complexity for both `Get` and `Put` operations.

## Features
- **Thread-Safe:** Utilizes `sync.RWMutex` for concurrent access.
- **O(1) Operations:** Efficient `Get` and `Put` operations using a hash map and doubly linked list.
- **LRU Eviction:** Automatically evicts the least recently used item when the cache exceeds its capacity.
- **No External Dependencies:** Built using only Go's standard library.
- **Benchmarking:** Includes a simple benchmark function to measure performance.

## Requirements
- Go 1.18 or later

## Usage
The cache is implemented in the `main.go` file, which includes a `main` function demonstrating basic usage and benchmarking. Below is an example of how to use the cache:

```go
package main

import "fmt"

// Assume LRUCache and related structs/methods are defined

func main() {
    cache := NewLRUCache(100) // Create a cache with capacity 100

    // Add key-value pairs
    cache.Put("key1", "value1")
    cache.Put("key2", 42)
    cache.Put("key3", true)

    // Retrieve values
    if val, ok := cache.Get("key1"); ok {
        fmt.Printf("key1: %v\n", val) // Output: key1: value1
    }
    if val, ok := cache.Get("key2"); ok {
        fmt.Printf("key2: %v\n", val) // Output: key2: 42
    }
    if _, ok := cache.Get("key4"); !ok {
        fmt.Println("key4: not found") // Output: key4: not found
    }
}
````

### Running the Program

1. Save the code in a file named `main.go`.
2. Run the program using:

   ```bash
   go run main.go
   ```

The program will execute the example usage and run a benchmark test, displaying the time taken for `Put` and `Get` operations.

## Benchmarking

The `main` function includes a `benchmarkLRU` function that tests the performance of `Put` and `Get` operations for a specified number of iterations. Example output:

```
Benchmarking LRU Cache:
Put 1000 items: 337.814µs
Get 1000 items: 175.019µs
```

## Code Structure

* **Node:** Struct representing a node in the doubly linked list, containing key, value, and pointers to previous/next nodes.

* **LRUCache:** Main cache struct with fields for capacity, size, cache map, head/tail sentinels, and a mutex for thread safety.

* **Methods:**

  * `NewLRUCache(capacity int)`: Initializes a new cache.
  * `Get(key string)`: Retrieves a value by key and moves the accessed item to the front.
  * `Put(key string, value interface{})`: Inserts or updates a key-value pair, evicting the least recently used item if necessary.
  * Helper methods for list manipulation (`moveToFront`, `addToFront`, `removeNode`, `removeTail`).

* **Main Function:** Demonstrates usage and runs benchmarks.

## Design Choices

* **Doubly Linked List + Hash Map:** Ensures O(1) time complexity for both `Get` and `Put`.
* **Sentinel Nodes:** Simplifies list operations by avoiding edge cases for empty lists.
* **Thread Safety:** Uses `sync.RWMutex` for efficient read-heavy workloads while ensuring safe writes.
* **Generic Value Type:** Uses `interface{}` for flexibility in storing different value types.

## Limitations

* The cache stores values as `interface{}`, requiring type assertions when retrieving values.
* No persistence; the cache is in-memory only.
* No advanced features like time-based expiration or cache statistics.
