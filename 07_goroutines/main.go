// ============================================================================
// TOPIC 07: GOROUTINES & CONCURRENCY
// Run: go run ./07_goroutines/
// Run with race detector: go run -race ./07_goroutines/
// ============================================================================
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	fmt.Print("\n========== GOROUTINES ==========\n")
	goroutineBasics()
	goroutineVsThread()
	raceCondition()
	closureGotcha()
	goroutineLeaks()
}

// --- 1. Goroutine Basics ---
// Interview Q: "What is a goroutine?"
// Lightweight thread managed by Go runtime (not OS). Initial stack ~2KB
// (vs ~1MB for OS threads). Multiplexed onto OS threads by scheduler (M:N).

func goroutineBasics() {
	fmt.Println("--- 1. Goroutine Basics ---")
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("  goroutine %d running on thread\n", id)
		}(i)
	}
	wg.Wait()

	fmt.Printf("Active goroutines: %d\n", runtime.NumGoroutine())
	fmt.Printf("GOMAXPROCS: %d (num logical CPUs)\n", runtime.GOMAXPROCS(0))
	fmt.Println()
}

// --- 2. Goroutine vs Thread ---
// Interview Q: "How are goroutines different from OS threads?"
func goroutineVsThread() {
	fmt.Println("--- 2. Goroutine vs Thread ---")
	fmt.Println("  | Feature     | Goroutine      | OS Thread   |")
	fmt.Println("  |-------------|----------------|-------------|")
	fmt.Println("  | Stack       | ~2KB (grows)   | ~1MB fixed  |")
	fmt.Println("  | Creation    | ~1us           | ~1ms        |")
	fmt.Println("  | Scheduling  | Go runtime     | OS kernel   |")
	fmt.Println("  | Switching   | ~200ns         | ~1-2us      |")
	fmt.Println("  | Count       | 100K+ easy     | ~10K max    |")
	fmt.Println("  | Model       | M:N (M goro on N threads)    |")
	fmt.Println()
}

// --- 3. Race Condition ---
// Interview Q: "What is a race condition? How do you detect it?"
// Two goroutines access shared data, at least one writes, no synchronization.
// Detect with: go run -race ./

func raceCondition() {
	fmt.Println("--- 3. Race Condition ---")

	// UNSAFE version (has race condition)
	counter := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // RACE! multiple goroutines read+write
		}()
	}
	wg.Wait()
	fmt.Printf("  Unsafe counter: %d (expected 1000, got less due to race)\n", counter)

	// SAFE version with Mutex
	counter = 0
	var mu sync.Mutex
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Printf("  Safe counter (mutex): %d\n", counter)
	fmt.Println()
}

// --- 4. Closure Gotcha in Goroutines ---
// Interview Q: "What's the loop variable capture problem?"

func closureGotcha() {
	fmt.Println("--- 4. Closure Gotcha ---")
	var wg sync.WaitGroup

	// PROBLEM (pre Go 1.22): all goroutines share the same 'i'
	fmt.Print("  Pre-1.22 gotcha (pass as param to fix): ")
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) { // FIX: pass i as parameter
			defer wg.Done()
			fmt.Printf("%d ", n)
		}(i)
	}
	wg.Wait()
	fmt.Println()

	// Go 1.22+: each iteration gets its own variable (fixed!)
	// But you should still know the old behavior for interviews.
	fmt.Println()
}

// --- 5. Goroutine Leaks ---
// Interview Q: "What is a goroutine leak? How do you prevent it?"
// A goroutine that never exits. Common causes:
// - Blocked on channel with no sender/receiver
// - Infinite loop without exit
// - Waiting for lock that's never released

func goroutineLeaks() {
	fmt.Println("--- 5. Goroutine Leaks ---")

	// LEAK: goroutine blocked forever on channel
	// func leaky() {
	//     ch := make(chan int)
	//     go func() {
	//         val := <-ch  // blocked forever - no one sends
	//         fmt.Println(val)
	//     }()
	//     // ch is never written to, goroutine leaks!
	// }

	// FIX: use context for cancellation
	before := runtime.NumGoroutine()
	done := make(chan struct{})
	go func() {
		select {
		case <-done:
			return // clean exit
		case <-time.After(5 * time.Second):
			return // timeout safety net
		}
	}()
	close(done) // signal goroutine to exit
	time.Sleep(10 * time.Millisecond)
	after := runtime.NumGoroutine()
	fmt.Printf("  Goroutines before=%d, after=%d (no leak)\n", before, after)

	// Prevention strategies:
	// 1. Always have a way to signal goroutines to stop (context, done channel)
	// 2. Use buffered channels when sender might not have a receiver
	// 3. Set timeouts on blocking operations
	// 4. Use goleak in tests to detect leaks

	fmt.Print("\n========== END GOROUTINES ==========")
}
