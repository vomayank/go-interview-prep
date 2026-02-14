// ============================================================================
// TOPIC 12: TESTING & BENCHMARKING
// Run tests:     go test -v ./12_testing/
// Run benchmarks: go test -bench=. -benchmem ./12_testing/
// ============================================================================
package main

import "fmt"

// Functions to test
func Add(a, b int) int { return a + b }
func Fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}
func IsPalindrome(s string) bool {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	fmt.Println("This package demonstrates testing.")
	fmt.Println("Run: go test -v ./12_testing/")
	fmt.Println("Run: go test -bench=. -benchmem ./12_testing/")
}
