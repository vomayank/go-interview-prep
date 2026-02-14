// ============================================================================
// TOPIC 14: GOTCHAS & TRICKY INTERVIEW QUESTIONS
// Run: go run ./14_gotchas/
// ============================================================================
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Print("\n========== GOTCHAS & TRICKY QUESTIONS ==========\n")
	sliceAppendGotcha()
	nilSliceVsEmpty()
	mapIterationOrder()
	deferGotchas()
	stringInternals()
	interfaceNilGotcha()
	shadowingGotcha()
	copyGotcha()
}

// --- 1. Slice Append Side Effects ---
func sliceAppendGotcha() {
	fmt.Println("--- 1. Slice Append Side Effects ---")

	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]       // [2, 3], shares backing array, cap=4
	b = append(b, 99) // overwrites a[3]!
	fmt.Printf("  a = %v (a[3] was overwritten!)\n", a)
	fmt.Printf("  b = %v\n", b)

	// FIX: use full slice expression
	a = []int{1, 2, 3, 4, 5}
	c := a[1:3:3]     // cap=2, forces new allocation
	c = append(c, 99) // new backing array
	fmt.Printf("  a = %v (protected!)\n", a)
	fmt.Printf("  c = %v\n", c)
	fmt.Println()
}

// --- 2. nil Slice vs Empty Slice ---
func nilSliceVsEmpty() {
	fmt.Println("--- 2. nil Slice vs Empty Slice ---")

	var nilSlice []int          // nil
	emptySlice := []int{}       // not nil
	makeSlice := make([]int, 0) // not nil

	fmt.Printf("  nil:   %v, nil=%t, len=%d\n", nilSlice, nilSlice == nil, len(nilSlice))
	fmt.Printf("  empty: %v, nil=%t, len=%d\n", emptySlice, emptySlice == nil, len(emptySlice))
	fmt.Printf("  make:  %v, nil=%t, len=%d\n", makeSlice, makeSlice == nil, len(makeSlice))

	// JSON difference!
	j1, _ := json.Marshal(nilSlice)
	j2, _ := json.Marshal(emptySlice)
	fmt.Printf("  json nil:   %s\n", j1) // null
	fmt.Printf("  json empty: %s\n", j2) // []
	// Use make([]T, 0) or []T{} if you want [] in JSON, not null
	fmt.Println()
}

// --- 3. Map Iteration Order ---
func mapIterationOrder() {
	fmt.Println("--- 3. Map Iteration (Random Order) ---")
	m := map[int]string{1: "a", 2: "b", 3: "c"}
	fmt.Print("  run 1: ")
	for k := range m {
		fmt.Printf("%d ", k)
	}
	fmt.Print("\n  run 2: ")
	for k := range m {
		fmt.Printf("%d ", k)
	}
	fmt.Print("\n  (order is intentionally randomized by Go runtime)")
	fmt.Println()
}

// --- 4. Defer Gotchas ---
func deferGotchas() {
	fmt.Println("--- 4. Defer Gotchas ---")

	// Gotcha 1: defer args evaluated immediately
	x := 10
	defer fmt.Printf("  deferred x=%d (evaluated at defer time)\n", x)
	x = 20
	fmt.Printf("  current x=%d\n", x)

	// Gotcha 2: defer with named return - CAN modify return value
	fmt.Printf("  tripleReturn: %d\n", tripleReturn())

	// Gotcha 3: defer in loop keeps resources open
	// for _, f := range files {
	//     file, _ := os.Open(f)
	//     defer file.Close()    // BAD: all stay open until function returns
	// }
	fmt.Println()
}

func tripleReturn() (result int) {
	defer func() { result *= 3 }()
	return 10 // sets result=10, then defer triples to 30
}

// --- 5. String Internals ---
func stringInternals() {
	fmt.Println("--- 5. String Internals ---")

	// Strings are immutable byte sequences (UTF-8)
	s := "Hello, 世界"
	fmt.Printf("  string: %s\n", s)
	fmt.Printf("  len (bytes): %d\n", len(s))         // 13 (bytes)
	fmt.Printf("  len (runes): %d\n", len([]rune(s))) // 9 (characters)

	// Indexing gives BYTES, not characters
	fmt.Printf("  s[0] = %d (%c) -- byte, not rune\n", s[0], s[0])

	// Range iterates RUNES (with byte offset)
	fmt.Print("  range: ")
	for i, r := range s {
		fmt.Printf("[%d]%c ", i, r) // i is byte offset
	}
	fmt.Println()

	// String concatenation: + creates new string each time (O(n))
	// For many concats, use strings.Builder
	fmt.Println()
}

// --- 6. Interface nil Gotcha (repeat - it's THAT important) ---
func interfaceNilGotcha() {
	fmt.Println("--- 6. Interface nil Gotcha ---")

	// This is the most common Go interview trap
	var err error = returnsNilPointer()
	fmt.Printf("  err == nil? %t (SURPRISE! it's false)\n", err == nil)
	fmt.Printf("  err type: %T, value: %v\n", err, err)

	// FIX: return nil explicitly, not a typed nil
	err = returnsNilCorrectly()
	fmt.Printf("  correct: err == nil? %t\n", err == nil)
	fmt.Println()
}

type MyError struct{ msg string }

func (e *MyError) Error() string { return e.msg }

func returnsNilPointer() error {
	var err *MyError = nil
	return err // returns interface{type: *MyError, value: nil} -- NOT nil interface!
}

func returnsNilCorrectly() error {
	var err *MyError = nil
	if err != nil {
		return err
	}
	return nil // explicitly return nil
}

// --- 7. Variable Shadowing ---
func shadowingGotcha() {
	fmt.Println("--- 7. Variable Shadowing ---")

	x := 1
	fmt.Printf("  outer x = %d\n", x)
	{
		x := 2 // NEW variable, shadows outer x
		fmt.Printf("  inner x = %d\n", x)
	}
	fmt.Printf("  outer x = %d (unchanged)\n", x)

	// Dangerous with err
	var err error
	if true {
		val, err := "value", fmt.Errorf("oops") // shadows outer err!
		fmt.Printf("  inner: val=%s, err=%v\n", val, err)
	}
	fmt.Printf("  outer err = %v (nil! shadowed inside if)\n", err)
	fmt.Println()
}

// --- 8. Copy Gotcha ---
func copyGotcha() {
	fmt.Println("--- 8. Struct Copy with Pointer Fields ---")

	type Data struct {
		Name   string
		Scores *[]int
	}

	scores := []int{90, 85, 92}
	d1 := Data{Name: "Alice", Scores: &scores}
	d2 := d1 // shallow copy - Scores pointer is shared!

	(*d2.Scores)[0] = 100
	fmt.Printf("  d1.Scores = %v (modified via d2!)\n", *d1.Scores)
	fmt.Printf("  d2.Scores = %v\n", *d2.Scores)
	fmt.Println("  Structs with pointer fields need deep copy!")

	fmt.Print("\n========== END GOTCHAS ==========")
}
