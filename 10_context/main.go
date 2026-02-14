// ============================================================================
// TOPIC 10: CONTEXT PACKAGE
// Run: go run ./10_context/
// ============================================================================
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fmt.Print("\n========== CONTEXT ==========\n")
	contextBasics()
	withCancel()
	withTimeout()
	withValue()
	contextRules()
}

// --- 1. Context Basics ---
// Interview Q: "What is context in Go? Why is it needed?"
// context carries deadlines, cancellation signals, and request-scoped values
// across API boundaries and goroutines. First param of functions by convention.

func contextBasics() {
	fmt.Println("--- 1. Context Basics ---")
	fmt.Println("  context.Background() - root context, never cancelled")
	fmt.Println("  context.TODO()       - placeholder when unsure which context to use")
	fmt.Println("  context.WithCancel   - manual cancellation")
	fmt.Println("  context.WithTimeout  - auto-cancel after duration")
	fmt.Println("  context.WithDeadline - auto-cancel at specific time")
	fmt.Println("  context.WithValue    - attach request-scoped data")
	fmt.Println()
}

// --- 2. WithCancel ---
// Interview Q: "How does context cancellation propagate?"
// Cancelling a parent context cancels ALL children.

func withCancel() {
	fmt.Println("--- 2. WithCancel ---")
	ctx, cancel := context.WithCancel(context.Background())

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				fmt.Printf("  worker stopped: %v\n", ctx.Err())
				return
			default:
				time.Sleep(10 * time.Millisecond)
			}
		}
	}(ctx)

	time.Sleep(50 * time.Millisecond)
	cancel() // signal all goroutines using this context to stop
	time.Sleep(20 * time.Millisecond)
	fmt.Println()
}

// --- 3. WithTimeout ---
// Interview Q: "How do you implement request timeouts?"

func withTimeout() {
	fmt.Println("--- 3. WithTimeout ---")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel() // always call cancel to release resources

	result := make(chan string, 1)
	go func() {
		time.Sleep(100 * time.Millisecond) // simulate slow work
		result <- "done"
	}()

	select {
	case r := <-result:
		fmt.Printf("  result: %s\n", r)
	case <-ctx.Done():
		fmt.Printf("  timeout: %v\n", ctx.Err()) // context.DeadlineExceeded
	}
	fmt.Println()
}

// --- 4. WithValue ---
// Interview Q: "When should you use context.WithValue?"
// ONLY for request-scoped data that transits process/API boundaries.
// NOT for passing function parameters. Use typed keys to avoid collisions.

type contextKey string

const (
	requestIDKey contextKey = "requestID"
	userIDKey    contextKey = "userID"
)

func withValue() {
	fmt.Println("--- 4. WithValue ---")
	ctx := context.Background()
	ctx = context.WithValue(ctx, requestIDKey, "req-12345")
	ctx = context.WithValue(ctx, userIDKey, 42)

	handleRequest(ctx)
	fmt.Println()
}

func handleRequest(ctx context.Context) {
	reqID := ctx.Value(requestIDKey).(string)
	userID := ctx.Value(userIDKey).(int)
	fmt.Printf("  handling request: reqID=%s, userID=%d\n", reqID, userID)
}

// --- 5. Context Rules ---
func contextRules() {
	fmt.Println("--- 5. Context Rules ---")
	fmt.Println("  1. Context is the FIRST parameter: func DoWork(ctx context.Context, ...)")
	fmt.Println("  2. Do NOT store context in structs")
	fmt.Println("  3. Pass context explicitly, never nil - use context.TODO() if unsure")
	fmt.Println("  4. WithValue only for request-scoped data, not function params")
	fmt.Println("  5. Always call cancel() (defer cancel()) to free resources")
	fmt.Println("  6. context.Err() returns nil, Canceled, or DeadlineExceeded")
	fmt.Println("  7. ctx.Done() returns a channel closed when context is cancelled")

	fmt.Print("\n========== END CONTEXT ==========")
}
