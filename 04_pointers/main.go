// ============================================================================
// TOPIC 04: POINTERS & MEMORY
// Run: go run ./04_pointers/
// ============================================================================
package main

import "fmt"

func main() {
	fmt.Print("\n========== POINTERS & MEMORY ==========\n")
	pointerBasics()
	passByValue()
	pointerReceivers()
	nilPointers()
	stackVsHeap()
}

// --- 1. Pointer Basics ---
// & = address-of, * = dereference. No pointer arithmetic in Go.
func pointerBasics() {
	fmt.Println("--- 1. Pointer Basics ---")
	x := 42
	p := &x
	fmt.Printf("x=%d, &x=%p, p=%p, *p=%d\n", x, &x, p, *p)
	*p = 100
	fmt.Printf("After *p=100: x=%d\n", x)
	pp := &p
	fmt.Printf("**pp = %d\n", **pp)
	fmt.Println()
}

// --- 2. Pass By Value ---
// Go is ALWAYS pass by value. Slices/maps/channels contain internal pointers
// so they APPEAR to be pass-by-reference but technically aren't.
func passByValue() {
	fmt.Println("--- 2. Pass By Value ---")
	x := 10
	incrementValue(x)
	fmt.Printf("After incrementValue: x=%d (unchanged)\n", x)
	incrementPointer(&x)
	fmt.Printf("After incrementPointer: x=%d (modified!)\n", x)

	s := []int{1, 2, 3}
	modifySlice(s)
	fmt.Printf("After modifySlice: s=%v (elements modified - shared backing array)\n", s)
	appendToSlice(s)
	fmt.Printf("After appendToSlice: s=%v (len unchanged - header was copied)\n", s)
	fmt.Println()
}

func incrementValue(x int)    { x++ }
func incrementPointer(x *int) { *x++ }
func modifySlice(s []int)     { s[0] = 999 }
func appendToSlice(s []int)   { s = append(s, 4); _ = s }

// --- 3. Pointer Receivers ---
type Counter struct{ count int }

func (c Counter) ValueInc() Counter { c.count++; return c }
func (c *Counter) PtrInc()          { c.count++ }

func pointerReceivers() {
	fmt.Println("--- 3. Pointer Receivers ---")
	c := Counter{0}
	c.ValueInc() // discarded - c unchanged
	fmt.Printf("ValueInc discarded: %d\n", c.count)
	c = c.ValueInc() // must capture
	fmt.Printf("ValueInc captured: %d\n", c.count)
	c.PtrInc()
	fmt.Printf("PtrInc: %d\n", c.count)
	fmt.Println()
}

// --- 4. Nil Pointers ---
// Dereferencing nil -> panic. But you CAN call methods on nil receivers.
type LinkedList struct {
	Value int
	Next  *LinkedList
}

func (l *LinkedList) Length() int {
	if l == nil {
		return 0
	}
	return 1 + l.Next.Length()
}

func nilPointers() {
	fmt.Println("--- 4. Nil Pointers ---")
	var p *int
	fmt.Printf("nil pointer: %v\n", p)
	if p != nil {
		fmt.Println(*p)
	} else {
		fmt.Println("nil check prevented panic")
	}
	var list *LinkedList
	fmt.Printf("nil list length: %d\n", list.Length())
	fmt.Println()
}

// --- 5. Stack vs Heap (Escape Analysis) ---
// Compiler decides via escape analysis. If variable outlives function -> heap.
// Run: go build -gcflags="-m" ./04_pointers/ to see what escapes.
func stackVsHeap() {
	fmt.Println("--- 5. Stack vs Heap ---")
	x := 42
	fmt.Printf("x=%d (likely stack)\n", x)
	p := createOnHeap()
	fmt.Printf("*p=%d (heap - pointer returned)\n", *p)
	// Escape patterns: return pointer, store in global, send through channel,
	// closure capture, interface method call
	fmt.Print("\n========== END POINTERS ==========")
}

func createOnHeap() *int {
	x := 42
	return &x // safe in Go - x escapes to heap
}
