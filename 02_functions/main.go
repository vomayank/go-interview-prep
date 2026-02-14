// ============================================================================
// TOPIC 02: FUNCTIONS IN GO
// Run: go run ./02_functions/
// ============================================================================
// Covers: first-class functions, closures, variadic, named returns, defer,
//         panic/recover, methods, value vs pointer receivers
// ============================================================================

package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Print("\n========== FUNCTIONS ==========\n")

	basicFunctions()
	multipleReturns()
	namedReturns()
	variadicFunctions()
	firstClassFunctions()
	closures()
	deferDemo()
	panicRecoverDemo()
	methodsDemo()
}

// ============================================================================
// 1. BASIC FUNCTIONS
// ============================================================================

func add(a, b int) int { // same-type params can share type
	return a + b
}

func basicFunctions() {
	fmt.Println("--- 1. Basic Functions ---")
	fmt.Printf("add(3, 4) = %d\n", add(3, 4))
	fmt.Println()
}

// ============================================================================
// 2. MULTIPLE RETURN VALUES
// ============================================================================
// Interview Q: "How does Go handle multiple return values?"
// Go functions can return multiple values. The convention is (result, error).

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func multipleReturns() {
	fmt.Println("--- 2. Multiple Returns ---")

	result, err := divide(10, 3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10/3 = %.4f\n", result)
	}

	_, err = divide(10, 0)
	fmt.Printf("10/0 error: %v\n", err)
	fmt.Println()
}

// ============================================================================
// 3. NAMED RETURN VALUES
// ============================================================================
// Interview Q: "What are named returns? Should you use them?"
// Named returns declare variables at function scope. 'return' without args
// returns their current values ("naked return").
// Best practice: use for short functions or documenting what is returned.

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // naked return - returns x and y
}

func namedReturns() {
	fmt.Println("--- 3. Named Returns ---")
	x, y := split(17)
	fmt.Printf("split(17) = %d, %d\n", x, y)
	fmt.Println()
}

// ============================================================================
// 4. VARIADIC FUNCTIONS
// ============================================================================
// Interview Q: "How do variadic functions work?"
// Last parameter can be ...T. Caller can pass zero or more T values.
// Inside the function, it's a []T slice.

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func variadicFunctions() {
	fmt.Println("--- 4. Variadic Functions ---")

	fmt.Printf("sum() = %d\n", sum())
	fmt.Printf("sum(1,2,3) = %d\n", sum(1, 2, 3))

	// Passing a slice to variadic function: use ...
	nums := []int{10, 20, 30}
	fmt.Printf("sum(slice...) = %d\n", sum(nums...))
	// KEY: nums... unpacks the slice into individual arguments

	// fmt.Println is variadic: func Println(a ...interface{}) (n int, err error)
	fmt.Println()
}

// ============================================================================
// 5. FIRST-CLASS FUNCTIONS
// ============================================================================
// Interview Q: "Are functions first-class citizens in Go?"
// Yes! Functions can be assigned to variables, passed as arguments,
// and returned from other functions.

func applyOp(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// Function type for clarity
type transformer func(string) string

func applyTransform(s string, fn transformer) string {
	return fn(s)
}

func firstClassFunctions() {
	fmt.Println("--- 5. First-Class Functions ---")

	// Function as variable
	multiply := func(a, b int) int { return a * b }
	fmt.Printf("multiply(3, 4) = %d\n", multiply(3, 4))

	// Function as argument
	result := applyOp(10, 5, func(a, b int) int { return a - b })
	fmt.Printf("applyOp(10, 5, subtract) = %d\n", result)

	// Function type
	upper := applyTransform("hello", strings.ToUpper)
	fmt.Printf("applyTransform('hello', ToUpper) = %s\n", upper)
	fmt.Println()
}

// ============================================================================
// 6. CLOSURES
// ============================================================================
// Interview Q: "What is a closure in Go?"
// A closure is a function that references variables from outside its body.
// The function "closes over" those variables - they persist as long as
// the closure is reachable.

func makeCounter() func() int {
	count := 0 // this variable is captured by the closure
	return func() int {
		count++ // modifies the captured variable
		return count
	}
}

func makeAdder(x int) func(int) int {
	return func(y int) int {
		return x + y // x is captured from makeAdder's scope
	}
}

func closures() {
	fmt.Println("--- 6. Closures ---")

	// Each call to makeCounter creates independent state
	c1 := makeCounter()
	c2 := makeCounter()
	fmt.Printf("c1: %d, %d, %d\n", c1(), c1(), c1()) // 1, 2, 3
	fmt.Printf("c2: %d, %d\n", c2(), c2())           // 1, 2 (independent!)

	add5 := makeAdder(5)
	fmt.Printf("add5(3) = %d\n", add5(3))   // 8
	fmt.Printf("add5(10) = %d\n", add5(10)) // 15

	// INTERVIEW GOTCHA: Closure captures the variable, not the value!
	funcs := make([]func(), 3)
	for i := 0; i < 3; i++ {
		funcs[i] = func() {
			fmt.Printf("  i=%d", i) // captures 'i' by reference
		}
	}
	fmt.Print("Loop closure (Go 1.22+ fixes this): ")
	for _, f := range funcs {
		f() // In Go <1.22: all print 3. In Go 1.22+: prints 0, 1, 2
	}
	fmt.Println()

	// Classic fix (pre Go 1.22): shadow the variable
	funcs2 := make([]func(), 3)
	for i := 0; i < 3; i++ {
		i := i // shadow i - creates new variable per iteration
		funcs2[i] = func() {
			fmt.Printf("  i=%d", i)
		}
	}
	fmt.Print("Fixed closure: ")
	for _, f := range funcs2 {
		f() // prints 0, 1, 2
	}
	fmt.Println()
	fmt.Println()
}

// ============================================================================
// 7. DEFER
// ============================================================================
// Interview Q: "How does defer work? What order do deferred calls execute?"
// defer schedules a function call to run when the surrounding function RETURNS.
// Multiple defers execute in LIFO (stack) order - last defer runs first.
// Arguments to deferred function are evaluated IMMEDIATELY.

func deferDemo() {
	fmt.Println("--- 7. Defer ---")

	// LIFO order
	fmt.Print("LIFO order: ")
	for i := 0; i < 5; i++ {
		defer fmt.Printf("%d ", i) // args evaluated now, executed in reverse
	}
	// Will print: 4 3 2 1 0
	// But it prints when deferDemo returns, so we see it at the end

	// Common use: resource cleanup
	// f, err := os.Open("file.txt")
	// if err != nil { return err }
	// defer f.Close() // guaranteed to close even if panic occurs

	// GOTCHA: defer in a loop
	// for _, file := range files {
	//     f, _ := os.Open(file)
	//     defer f.Close() // BAD: all files stay open until function returns
	// }
	// FIX: wrap in a function
	// for _, file := range files {
	//     func() {
	//         f, _ := os.Open(file)
	//         defer f.Close() // closes at end of this anonymous function
	//     }()
	// }

	// Defer with named returns - defer CAN modify named return values
	fmt.Printf("\ndoubleReturn: %d\n", doubleReturn())
	fmt.Println()
}

func doubleReturn() (result int) {
	defer func() {
		result *= 2 // modifies the named return value!
	}()
	return 10 // sets result=10, then defer doubles it to 20
}

// ============================================================================
// 8. PANIC & RECOVER
// ============================================================================
// Interview Q: "When should you use panic vs returning an error?"
// panic: for truly unrecoverable errors (programming bugs, impossible states)
// error: for expected failures (file not found, network timeout, invalid input)
// recover: catches panics in the same goroutine, ONLY works inside deferred functions

func safeDiv(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered panic: %v", r)
		}
	}()

	// This would panic without recover
	return a / b, nil
}

func panicRecoverDemo() {
	fmt.Println("--- 8. Panic & Recover ---")

	result, err := safeDiv(10, 0)
	if err != nil {
		fmt.Printf("safeDiv(10, 0): error=%v\n", err)
	} else {
		fmt.Printf("safeDiv(10, 0): result=%d\n", result)
	}

	result, err = safeDiv(10, 2)
	fmt.Printf("safeDiv(10, 2): result=%d, err=%v\n", result, err)

	// KEY RULES:
	// 1. recover() only works inside a deferred function
	// 2. recover() returns nil if no panic occurred
	// 3. After recover(), normal execution continues from the deferred function
	// 4. Panics in one goroutine CANNOT be recovered in another goroutine
	fmt.Println()
}

// ============================================================================
// 9. METHODS & RECEIVERS
// ============================================================================
// Interview Q: "What is the difference between value and pointer receivers?"
// Value receiver: operates on a COPY - cannot modify the original
// Pointer receiver: operates on the ORIGINAL - can modify it
// Rule: if ANY method has a pointer receiver, ALL should have pointer receivers

type Rectangle struct {
	Width, Height float64
}

// Value receiver - gets a copy
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Value receiver - tries to modify, but modifies the COPY
func (r Rectangle) ScaleBroken(factor float64) {
	r.Width *= factor  // modifies copy, not original!
	r.Height *= factor // modifies copy, not original!
}

// Pointer receiver - modifies the original
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor  // modifies original
	r.Height *= factor // modifies original
}

// Pointer receiver - can return a reference
func (r *Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.1f x %.1f)", r.Width, r.Height)
}

func methodsDemo() {
	fmt.Println("--- 9. Methods & Receivers ---")

	r := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Area: %.1f\n", r.Area())

	r.ScaleBroken(2)
	fmt.Printf("After ScaleBroken(2): %s (unchanged!)\n", r.String())

	r.Scale(2)
	fmt.Printf("After Scale(2): %s (modified!)\n", r.String())

	// Go auto-dereferences: you can call pointer methods on values
	// and value methods on pointers
	rPtr := &Rectangle{Width: 3, Height: 4}
	fmt.Printf("Pointer: Area=%.1f\n", rPtr.Area()) // value method on pointer - OK!

	// KEY INTERVIEW POINTS:
	// 1. Use pointer receiver when you need to modify the receiver
	// 2. Use pointer receiver for large structs (avoid copying)
	// 3. CONSISTENCY: if one method has pointer receiver, all should
	// 4. Value receivers ARE safe for concurrent use (each goroutine gets a copy)
	// 5. Pointer receivers are NOT safe for concurrent use without synchronization

	fmt.Print("\n========== END FUNCTIONS ==========")
}
