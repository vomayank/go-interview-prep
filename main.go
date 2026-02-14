// ============================================================================
// GO INTERVIEW PREPARATION
// ============================================================================
// This is the entry point. Each topic is in its own subdirectory.
// Run any topic with: go run ./XX_topicname/
//
// Topics:
//   go run ./01_fundamentals/     - Types, zero values, constants, iota, control flow
//   go run ./02_functions/        - Closures, variadic, defer, panic/recover, methods
//   go run ./03_data_structures/  - Arrays, slices, maps, structs, embedding
//   go run ./04_pointers/         - Pointers, pass-by-value, escape analysis
//   go run ./05_interfaces/       - Implicit interfaces, type assertion, nil gotcha
//   go run ./06_error_handling/   - Custom errors, wrapping, errors.Is/As
//   go run ./07_goroutines/       - Goroutines, race conditions, leaks
//   go run ./08_channels/         - Buffered/unbuffered, select, deadlocks
//   go run ./09_sync/             - Mutex, WaitGroup, Once, atomic, sync.Pool
//   go run ./10_context/          - Cancel, timeout, deadline, values
//   go run ./11_generics/         - Type params, constraints, generic types
//   go run ./12_testing/          - go test -v ./12_testing/ (table-driven, benchmarks)
//   go run ./13_patterns/         - Worker pool, fan-in/out, pipeline, rate limiting
//   go run ./14_gotchas/          - Tricky interview questions and common pitfalls
// ============================================================================

package main

import "fmt"

func main() {
	fmt.Println("==============================================")
	fmt.Println("  GO INTERVIEW PREPARATION")
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("Run individual topics:")
	fmt.Println()

	topics := []struct{ dir, desc string }{
		{"01_fundamentals", "Types, zero values, constants, iota, control flow"},
		{"02_functions", "Closures, variadic, defer, panic/recover, methods"},
		{"03_data_structures", "Arrays, slices, maps, structs, embedding"},
		{"04_pointers", "Pointers, pass-by-value, escape analysis"},
		{"05_interfaces", "Implicit interfaces, type assertion, nil gotcha"},
		{"06_error_handling", "Custom errors, wrapping, errors.Is/As"},
		{"07_goroutines", "Goroutines, race conditions, leaks"},
		{"08_channels", "Buffered/unbuffered, select, deadlocks"},
		{"09_sync", "Mutex, WaitGroup, Once, atomic, sync.Pool"},
		{"10_context", "Cancel, timeout, deadline, values"},
		{"11_generics", "Type params, constraints, generic types"},
		{"12_testing", "Table-driven tests, benchmarks, examples"},
		{"13_patterns", "Worker pool, fan-in/out, pipeline, rate limiting"},
		{"14_gotchas", "Tricky interview questions & common pitfalls"},
	}

	for _, t := range topics {
		fmt.Printf("  go run ./%s/\n    -> %s\n\n", t.dir, t.desc)
	}

	fmt.Println("For testing:")
	fmt.Println("  go test -v ./12_testing/")
	fmt.Println("  go test -bench=. -benchmem ./12_testing/")
	fmt.Println()
	fmt.Println("For race detection:")
	fmt.Println("  go run -race ./07_goroutines/")
}
