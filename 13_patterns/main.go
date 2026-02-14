// ============================================================================
// TOPIC 13: COMMON INTERVIEW PATTERNS
// Run: go run ./13_patterns/
// ============================================================================
// Covers: worker pool, fan-in/fan-out, pipeline, rate limiting,
//
//	semaphore, graceful shutdown, retry with backoff
//
// ============================================================================
package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	fmt.Print("\n========== CONCURRENCY PATTERNS ==========\n")
	workerPool()
	fanOutFanIn()
	pipeline()
	rateLimiting()
	semaphore()
	gracefulShutdown()
}

// --- 1. Worker Pool ---
// Interview Q: "Implement a worker pool in Go"
// N workers read from a shared job channel and write results to a result channel.

func workerPool() {
	fmt.Println("--- 1. Worker Pool ---")

	const numWorkers = 3
	const numJobs = 10
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				time.Sleep(10 * time.Millisecond) // simulate work
				results <- job * job
			}
		}(w)
	}

	// Send jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Wait and close results
	go func() { wg.Wait(); close(results) }()

	// Collect results
	fmt.Print("  squares: ")
	for r := range results {
		fmt.Printf("%d ", r)
	}
	fmt.Println()
	fmt.Println()
}

// --- 2. Fan-Out / Fan-In ---
// Interview Q: "What is fan-out/fan-in?"
// Fan-out: multiple goroutines read from same channel (distribute work)
// Fan-in: multiple channels merged into one (aggregate results)

func fanOutFanIn() {
	fmt.Println("--- 2. Fan-Out / Fan-In ---")
	source := make(chan int, 10)

	// Fan-out: 3 workers process from source
	channels := make([]<-chan int, 3)
	for i := 0; i < 3; i++ {
		channels[i] = worker(source)
	}

	// Send data
	go func() {
		for i := 1; i <= 9; i++ {
			source <- i
		}
		close(source)
	}()

	// Fan-in: merge all worker outputs
	merged := merge(channels...)
	fmt.Print("  results: ")
	for v := range merged {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
	fmt.Println()
}

func worker(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * 10
		}
	}()
	return out
}

func merge(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	merged := make(chan int)
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				merged <- v
			}
		}(ch)
	}
	go func() { wg.Wait(); close(merged) }()
	return merged
}

// --- 3. Pipeline ---
// Interview Q: "What is a pipeline pattern?"
// Chain of stages. Each stage: receive from input, process, send to output.

func pipeline() {
	fmt.Println("--- 3. Pipeline ---")

	// Stage 1: generate numbers
	gen := func(nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for _, n := range nums {
				out <- n
			}
		}()
		return out
	}

	// Stage 2: square each number
	square := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				out <- n * n
			}
		}()
		return out
	}

	// Stage 3: filter even numbers
	filterEven := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				if n%2 == 0 {
					out <- n
				}
			}
		}()
		return out
	}

	// Connect pipeline: gen -> square -> filterEven
	result := filterEven(square(gen(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)))
	fmt.Print("  even squares: ")
	for v := range result {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
	fmt.Println()
}

// --- 4. Rate Limiting ---
// Interview Q: "How do you implement rate limiting in Go?"

func rateLimiting() {
	fmt.Println("--- 4. Rate Limiting ---")

	// Simple rate limiter with time.Ticker
	limiter := time.NewTicker(20 * time.Millisecond) // 50 requests/sec
	defer limiter.Stop()

	start := time.Now()
	for i := 0; i < 5; i++ {
		<-limiter.C // block until tick
		fmt.Printf("  request %d at %v\n", i, time.Since(start).Round(time.Millisecond))
	}

	// Bursty rate limiter: allow burst then rate limit
	bursty := make(chan time.Time, 3)
	for i := 0; i < 3; i++ {
		bursty <- time.Now() // pre-fill burst capacity
	}
	go func() {
		for t := range time.NewTicker(20 * time.Millisecond).C {
			bursty <- t
		}
	}()

	fmt.Print("  bursty: ")
	start = time.Now()
	for i := 0; i < 6; i++ {
		<-bursty
		fmt.Printf("%dms ", time.Since(start).Milliseconds())
	}
	fmt.Println()
	fmt.Println()
}

// --- 5. Semaphore ---
// Interview Q: "How do you limit concurrent goroutines?"
// Use a buffered channel as a semaphore.

func semaphore() {
	fmt.Println("--- 5. Semaphore ---")
	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent) // buffered channel as semaphore

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem <- struct{}{} // acquire (blocks if 3 already running)
			// simulate work
			time.Sleep(time.Duration(rand.Intn(30)) * time.Millisecond)
			fmt.Printf("  task %d done\n", id)
			<-sem // release
		}(i)
	}
	wg.Wait()
	fmt.Println()
}

// --- 6. Graceful Shutdown ---
// Interview Q: "How do you implement graceful shutdown?"

func gracefulShutdown() {
	fmt.Println("--- 6. Graceful Shutdown ---")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	// Simulate a long-running service
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("  worker: shutting down gracefully")
				// cleanup: flush buffers, close connections, etc.
				return
			default:
				time.Sleep(50 * time.Millisecond) // simulate work
			}
		}
	}()

	// In real code: catch os.Signal (SIGTERM)
	// sig := make(chan os.Signal, 1)
	// signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	// <-sig
	// cancel()

	wg.Wait()
	fmt.Println("  shutdown complete")
	fmt.Print("\n========== END PATTERNS ==========")
}
