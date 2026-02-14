// ============================================================================
// TOPIC 11: GENERICS (Go 1.18+)
// Run: go run ./11_generics/
// ============================================================================
package main

import (
	"cmp"
	"fmt"
)

func main() {
	fmt.Print("\n========== GENERICS ==========\n")
	genericFunctions()
	genericTypes()
	constraintInterfaces()
}

// --- 1. Generic Functions ---
// Interview Q: "How do generics work in Go?"
// Type parameters in square brackets. Constraints define what types are allowed.

// With generics: works for any ordered type
// cmp.Ordered includes all int/uint/float variants + string
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Multiple type parameters
func Map[T any, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

func Filter[T any](slice []T, pred func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

func Contains[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

func genericFunctions() {
	fmt.Println("--- 1. Generic Functions ---")
	fmt.Printf("Max(3, 7) = %d\n", Max(3, 7))
	fmt.Printf("Max(3.14, 2.71) = %.2f\n", Max(3.14, 2.71))
	fmt.Printf("Max('a', 'z') = %c\n", Max('a', 'z'))

	doubled := Map([]int{1, 2, 3}, func(x int) int { return x * 2 })
	fmt.Printf("Map double: %v\n", doubled)

	lengths := Map([]string{"hi", "hello", "hey"}, func(s string) int { return len(s) })
	fmt.Printf("Map lengths: %v\n", lengths)

	evens := Filter([]int{1, 2, 3, 4, 5}, func(x int) bool { return x%2 == 0 })
	fmt.Printf("Filter evens: %v\n", evens)

	fmt.Printf("Contains([1,2,3], 2) = %t\n", Contains([]int{1, 2, 3}, 2))
	fmt.Println()
}

// --- 2. Generic Types ---
// Interview Q: "Can you create generic data structures?"

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) { s.items = append(s.items, item) }
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}
func (s *Stack[T]) Len() int { return len(s.items) }

type Pair[T, U any] struct {
	First  T
	Second U
}

func genericTypes() {
	fmt.Println("--- 2. Generic Types ---")

	s := &Stack[int]{}
	s.Push(1)
	s.Push(2)
	s.Push(3)
	val, _ := s.Pop()
	fmt.Printf("Stack[int] pop: %d, len: %d\n", val, s.Len())

	ss := &Stack[string]{}
	ss.Push("hello")
	ss.Push("world")
	sval, _ := ss.Pop()
	fmt.Printf("Stack[string] pop: %s\n", sval)

	p := Pair[string, int]{"age", 30}
	fmt.Printf("Pair: %v\n", p)
	fmt.Println()
}

// --- 3. Constraint Interfaces ---
// Interview Q: "What are type constraints?"
// Constraints are interfaces that restrict type parameters.

// Built-in constraints:
//   any        = interface{} (no constraint)
//   comparable = supports == and != (can be map key)
//   cmp.Ordered = supports < > <= >= (from "cmp" package, Go 1.21+)

// Custom constraint using type union (|)
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~float32 | ~float64
}

// ~ means underlying type (includes type aliases)
type Celsius float64

func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

func constraintInterfaces() {
	fmt.Println("--- 3. Constraints ---")

	fmt.Printf("Sum ints: %d\n", Sum([]int{1, 2, 3, 4, 5}))
	fmt.Printf("Sum floats: %.1f\n", Sum([]float64{1.1, 2.2, 3.3}))

	temps := []Celsius{20.0, 25.5, 30.0}
	fmt.Printf("Sum Celsius: %.1f\n", Sum(temps)) // works because ~float64

	// Key constraints:
	// any          - accepts all types
	// comparable   - supports == (required for map keys)
	// cmp.Ordered  - supports < > <= >= (stdlib, Go 1.21+)

	fmt.Print("\n========== END GENERICS ==========")
}
