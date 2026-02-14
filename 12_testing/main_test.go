// ============================================================================
// TOPIC 12: TESTING FILE
// Run: go test -v ./12_testing/
// Run benchmarks: go test -bench=. -benchmem ./12_testing/
// ============================================================================
// Covers: table-driven tests, subtests, t.Helper, t.Cleanup,
//
//	benchmarks, examples, testing.Short
//
// ============================================================================
package main

import (
	"fmt"
	"testing"
)

// --- 1. Basic Test ---
// Interview Q: "How do you write tests in Go?"
// Test files end in _test.go. Test functions start with Test.
// Param is *testing.T. Use t.Error/t.Fatal for failures.

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d, want %d", got, want)
	}
}

// --- 2. Table-Driven Tests (THE Go testing pattern) ---
// Interview Q: "What are table-driven tests?"
// Define test cases as a slice of structs. Loop through them.
// This is the STANDARD way to test in Go.

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty string", "", true},
		{"single char", "a", true},
		{"palindrome", "racecar", true},
		{"not palindrome", "hello", false},
		{"even length", "abba", true},
		{"not palindrome 2", "abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // subtests!
			got := IsPalindrome(tt.input)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

// --- 3. t.Helper ---
// Marks a function as a test helper. When it fails, the error
// reports the caller's line, not the helper's.

func assertEqual(t *testing.T, got, want int) {
	t.Helper() // error will show caller's line number
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestAddWithHelper(t *testing.T) {
	assertEqual(t, Add(1, 1), 2)
	assertEqual(t, Add(0, 0), 0)
	assertEqual(t, Add(-1, 1), 0)
}

// --- 4. t.Cleanup ---
// Registers a cleanup function that runs after test completes.

func TestWithCleanup(t *testing.T) {
	t.Cleanup(func() {
		// runs after test, even on failure
		// use for: closing files, removing temp dirs, stopping servers
	})
	// test code here
}

// --- 5. Subtests (t.Run) ---
// Run specific subtest: go test -run TestReverse/unicode ./12_testing/

func TestReverse(t *testing.T) {
	t.Run("ascii", func(t *testing.T) {
		if Reverse("hello") != "olleh" {
			t.Error("failed ascii reverse")
		}
	})
	t.Run("empty", func(t *testing.T) {
		if Reverse("") != "" {
			t.Error("failed empty reverse")
		}
	})
	t.Run("unicode", func(t *testing.T) {
		if Reverse("Hello, 世界") != "界世 ,olleH" {
			t.Error("failed unicode reverse")
		}
	})
}

// --- 6. Benchmarks ---
// Interview Q: "How do you benchmark in Go?"
// Function starts with Benchmark, param *testing.B.
// b.N is auto-adjusted by the framework.

func BenchmarkFibonacci10(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(10)
	}
}

func BenchmarkFibonacci20(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(20)
	}
}

func BenchmarkReverse(b *testing.B) {
	s := "Hello, World! This is a benchmark test string."
	b.ResetTimer() // exclude setup time
	for i := 0; i < b.N; i++ {
		Reverse(s)
	}
}

// --- 7. Example Functions ---
// Serve as both documentation AND tests. Output is verified!

func ExampleReverse() {
	fmt.Println(Reverse("hello"))
	// Output: olleh
}

func ExampleIsPalindrome() {
	fmt.Println(IsPalindrome("racecar"))
	fmt.Println(IsPalindrome("hello"))
	// Output:
	// true
	// false
}

// --- 8. testing.Short ---
// Skip slow tests when running with -short flag.
// go test -short ./12_testing/

func TestSlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow test in short mode")
	}
	// expensive test here
}
