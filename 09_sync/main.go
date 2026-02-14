// ============================================================================
// TOPIC 09: SYNC PACKAGE
// Run: go run ./09_sync/
// ============================================================================
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	fmt.Print("\n========== SYNC PACKAGE ==========\n")
	mutexDemo()
	rwMutexDemo()
	waitGroupDemo()
	onceDemo()
	syncMapDemo()
	atomicDemo()
	syncPoolDemo()
}

// --- 1. Mutex ---
// Interview Q: "When do you use Mutex vs channels?"
// Mutex: protect shared state (simple read/write to shared data)
// Channels: communicate between goroutines (pass data/signals)
// Rule of thumb: "Share memory by communicating, don't communicate by sharing memory"

type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.v[key]++
}

func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}

func mutexDemo() {
	fmt.Println("--- 1. Mutex ---")
	c := SafeCounter{v: make(map[string]int)}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc("key")
		}()
	}
	wg.Wait()
	fmt.Printf("  counter: %d (always 1000)\n", c.Value("key"))

	// GOTCHA: Mutex is NOT reentrant! Locking twice in same goroutine = deadlock
	// GOTCHA: Always unlock with defer to handle panics
	// GOTCHA: Never copy a Mutex (pass by pointer)
	fmt.Println()
}

// --- 2. RWMutex ---
// Interview Q: "What is RWMutex?"
// Multiple readers OR one writer. Readers don't block each other.
// Use when reads greatly outnumber writes.

type Cache struct {
	mu    sync.RWMutex
	items map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock() // multiple goroutines can RLock simultaneously
	defer c.mu.RUnlock()
	val, ok := c.items[key]
	return val, ok
}

func (c *Cache) Set(key, val string) {
	c.mu.Lock() // exclusive lock - blocks everyone
	defer c.mu.Unlock()
	c.items[key] = val
}

func rwMutexDemo() {
	fmt.Println("--- 2. RWMutex ---")
	cache := &Cache{items: make(map[string]string)}
	cache.Set("hello", "world")
	val, _ := cache.Get("hello")
	fmt.Printf("  cache['hello'] = %s\n", val)
	fmt.Println()
}

// --- 3. WaitGroup ---
// Interview Q: "How do you wait for multiple goroutines to finish?"
// Add(n) before launching, Done() in goroutine, Wait() to block until zero.

func waitGroupDemo() {
	fmt.Println("--- 3. WaitGroup ---")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // MUST call before go, not inside goroutine
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
			fmt.Printf("  worker %d done\n", id)
		}(i)
	}
	wg.Wait()
	fmt.Println("  all workers finished")
	// GOTCHA: wg.Add() must happen before wg.Wait()
	// GOTCHA: never copy a WaitGroup
	fmt.Println()
}

// --- 4. sync.Once ---
// Interview Q: "How do you ensure something runs exactly once?"
// sync.Once guarantees the function runs exactly once, even from multiple goroutines.
// Common use: singleton initialization, one-time setup.

var (
	instance *Database
	once     sync.Once
)

type Database struct{ Name string }

func GetDB() *Database {
	once.Do(func() {
		fmt.Println("  initializing database (runs only once)")
		instance = &Database{Name: "production"}
	})
	return instance
}

func onceDemo() {
	fmt.Println("--- 4. sync.Once ---")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db := GetDB()
			_ = db
		}()
	}
	wg.Wait()
	fmt.Printf("  db.Name: %s\n", GetDB().Name)
	fmt.Println()
}

// --- 5. sync.Map ---
// Interview Q: "When do you use sync.Map vs map+Mutex?"
// sync.Map: optimized for two patterns:
//   1. Key written once, read many times (cache)
//   2. Multiple goroutines read/write disjoint key sets
// Otherwise, map+RWMutex is usually better.

func syncMapDemo() {
	fmt.Println("--- 5. sync.Map ---")
	var m sync.Map

	// Store
	m.Store("key1", "value1")
	m.Store("key2", 42)

	// Load
	val, ok := m.Load("key1")
	fmt.Printf("  key1: %v, ok=%t\n", val, ok)

	// LoadOrStore: returns existing value if present, otherwise stores
	actual, loaded := m.LoadOrStore("key3", "new")
	fmt.Printf("  key3: %v, loaded=%t (was stored)\n", actual, loaded)

	// Range (iterate - no guaranteed order)
	m.Range(func(key, value interface{}) bool {
		fmt.Printf("  %v: %v\n", key, value)
		return true // continue iteration
	})

	// Delete
	m.Delete("key1")
	fmt.Println()
}

// --- 6. Atomic Operations ---
// Interview Q: "When do you use atomic vs mutex?"
// Atomics: for simple numeric operations (Counter, flags). Lock-free, faster.
// Mutex: for complex operations or protecting multiple variables.

func atomicDemo() {
	fmt.Println("--- 6. Atomic ---")
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1) // atomic increment, no mutex needed
		}()
	}
	wg.Wait()
	fmt.Printf("  atomic counter: %d\n", atomic.LoadInt64(&counter))

	// Common atomic operations:
	// atomic.AddInt64, atomic.LoadInt64, atomic.StoreInt64
	// atomic.CompareAndSwapInt64 (CAS - for lock-free algorithms)
	var flag int32
	swapped := atomic.CompareAndSwapInt32(&flag, 0, 1)
	fmt.Printf("  CAS: swapped=%t, flag=%d\n", swapped, flag)
	fmt.Println()
}

// --- 7. sync.Pool ---
// Interview Q: "What is sync.Pool?"
// Temporary object cache. Objects may be removed at any time (before GC).
// Use for expensive-to-create objects that are frequently allocated/freed.

func syncPoolDemo() {
	fmt.Println("--- 7. sync.Pool ---")
	pool := &sync.Pool{
		New: func() interface{} {
			fmt.Println("  creating new buffer")
			return make([]byte, 1024)
		},
	}

	// Get creates or reuses
	buf := pool.Get().([]byte)
	fmt.Printf("  got buffer: len=%d\n", len(buf))

	// Put returns to pool for reuse
	pool.Put(buf)

	// Next Get reuses the pooled object
	buf2 := pool.Get().([]byte)
	fmt.Printf("  reused buffer: len=%d\n", len(buf2))

	fmt.Print("\n========== END SYNC ==========")
}
