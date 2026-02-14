// ============================================================================
// TOPIC 08: CHANNELS & SELECT
// Run: go run ./08_channels/
// ============================================================================
package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Print("\n========== CHANNELS ==========\n")
	unbufferedChannels()
	bufferedChannels()
	directionalChannels()
	selectStatement()
	rangeOverChannel()
	nilChannelBehavior()
	deadlockPatterns()
}

// --- 1. Unbuffered Channels ---
// Interview Q: "What's the difference between buffered and unbuffered channels?"
// Unbuffered: send blocks until receiver is ready (synchronous handshake)
// Buffered: send blocks only when buffer is full

func unbufferedChannels() {
	fmt.Println("--- 1. Unbuffered Channels ---")
	ch := make(chan string) // unbuffered

	go func() {
		ch <- "hello" // blocks until main receives
		fmt.Println("  sender: sent")
	}()

	msg := <-ch // blocks until goroutine sends
	fmt.Printf("  receiver: got %q\n", msg)
	time.Sleep(10 * time.Millisecond) // let sender print
	fmt.Println()
}

// --- 2. Buffered Channels ---
func bufferedChannels() {
	fmt.Println("--- 2. Buffered Channels ---")
	ch := make(chan int, 3) // buffer size 3

	// Can send without blocking until buffer full
	ch <- 1
	ch <- 2
	ch <- 3
	// ch <- 4  // would block! buffer full

	fmt.Printf("  len=%d, cap=%d\n", len(ch), cap(ch))
	fmt.Printf("  received: %d, %d, %d\n", <-ch, <-ch, <-ch)

	// When to use buffered vs unbuffered:
	// Unbuffered: synchronization needed (producer waits for consumer)
	// Buffered: decouple producer/consumer speed, known bound on pending items
	fmt.Println()
}

// --- 3. Directional Channels ---
// Interview Q: "What are directional channels?"
// chan<- T: send-only, <-chan T: receive-only
// Used in function signatures for type safety.

func producer(out chan<- int) { // can only send
	for i := 0; i < 5; i++ {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) { // can only receive
	for v := range in {
		fmt.Printf("%d ", v)
	}
}

func directionalChannels() {
	fmt.Println("--- 3. Directional Channels ---")
	ch := make(chan int, 5) // bidirectional
	producer(ch)            // converts to send-only
	fmt.Print("  ")
	consumer(ch) // converts to receive-only
	fmt.Println()
	fmt.Println()
}

// --- 4. Select Statement ---
// Interview Q: "What is select in Go?"
// select lets a goroutine wait on multiple channel operations.
// Like switch, but for channels. Blocks until one case is ready.
// If multiple ready, picks one at RANDOM.

func selectStatement() {
	fmt.Println("--- 4. Select ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() { time.Sleep(50 * time.Millisecond); ch1 <- "one" }()
	go func() { time.Sleep(30 * time.Millisecond); ch2 <- "two" }()

	// Wait for first response
	select {
	case msg := <-ch1:
		fmt.Printf("  received from ch1: %s\n", msg)
	case msg := <-ch2:
		fmt.Printf("  received from ch2: %s\n", msg)
	}

	// Select with timeout
	ch := make(chan int)
	select {
	case v := <-ch:
		fmt.Printf("  got: %d\n", v)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("  timeout!")
	}

	// Non-blocking select (with default)
	select {
	case v := <-ch:
		fmt.Printf("  got: %d\n", v)
	default:
		fmt.Println("  non-blocking: no data available")
	}
	fmt.Println()
}

// --- 5. Range Over Channel ---
// Receives values until the channel is CLOSED.
func rangeOverChannel() {
	fmt.Println("--- 5. Range Over Channel ---")
	ch := make(chan int, 5)
	go func() {
		for i := 0; i < 5; i++ {
			ch <- i * i
		}
		close(ch) // MUST close, or range blocks forever
	}()

	fmt.Print("  squares: ")
	for v := range ch {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// After close: receives return zero value immediately
	v, ok := <-ch
	fmt.Printf("  after close: val=%d, ok=%t\n", v, ok)
	// Sending to closed channel: PANIC!
	fmt.Println()
}

// --- 6. Nil Channel Behavior ---
// Interview Q: "What happens with nil channels?"
// Send to nil: blocks forever. Receive from nil: blocks forever.
// Useful in select to dynamically disable cases.

func nilChannelBehavior() {
	fmt.Println("--- 6. Nil Channel ---")
	var ch chan int // nil

	// Using nil channel in select to disable a case
	a := make(chan int, 1)
	a <- 42

	select {
	case v := <-a:
		fmt.Printf("  got from a: %d\n", v)
		a = nil // disable this case for future selects
	case v := <-ch:
		fmt.Printf("  got from nil: %d (never happens)\n", v)
	default:
		fmt.Println("  default")
	}
	fmt.Println()
}

// --- 7. Deadlock Patterns ---
func deadlockPatterns() {
	fmt.Println("--- 7. Common Deadlock Patterns ---")
	fmt.Println("  // Deadlock 1: unbuffered channel, no receiver")
	fmt.Println("  ch := make(chan int)")
	fmt.Println("  ch <- 1  // blocks forever, nobody reads")
	fmt.Println()
	fmt.Println("  // Deadlock 2: reading from unbuffered, no sender")
	fmt.Println("  ch := make(chan int)")
	fmt.Println("  <-ch  // blocks forever, nobody writes")
	fmt.Println()
	fmt.Println("  // Deadlock 3: wrong channel direction")
	fmt.Println("  // When all goroutines are asleep -> 'fatal error: all goroutines are asleep - deadlock!'")

	fmt.Print("\n========== END CHANNELS ==========")
}
