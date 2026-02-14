// ============================================================================
// TOPIC 06: ERROR HANDLING
// Run: go run ./06_error_handling/
// ============================================================================
package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Print("\n========== ERROR HANDLING ==========\n")
	errorBasics()
	customErrors()
	wrappingErrors()
	sentinelErrors()
	errorsIsAs()
}

// --- 1. Error Basics ---
// Interview Q: "How does error handling work in Go?"
// Go uses explicit error returns. No exceptions. Convention: error is last return.

func errorBasics() {
	fmt.Println("--- 1. Error Basics ---")

	result, err := divide(10, 3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10/3 = %.4f\n", result)
	}

	_, err = divide(10, 0)
	fmt.Printf("10/0: %v\n", err)

	// The error interface is simple:
	// type error interface {
	//     Error() string
	// }
	fmt.Println()
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %.0f by zero", a)
	}
	return a / b, nil
}

// --- 2. Custom Errors ---
// Interview Q: "How do you create custom error types?"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s - %s", e.Field, e.Message)
}

type NotFoundError struct {
	ID       int
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with ID %d not found", e.Resource, e.ID)
}

func customErrors() {
	fmt.Println("--- 2. Custom Errors ---")

	err := validateAge(-5)
	fmt.Printf("validateAge(-5): %v\n", err)

	err = findUser(999)
	fmt.Printf("findUser(999): %v\n", err)
	fmt.Println()
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "must be non-negative"}
	}
	return nil
}

func findUser(id int) error {
	return &NotFoundError{ID: id, Resource: "User"}
}

// --- 3. Error Wrapping (Go 1.13+) ---
// Interview Q: "How do you wrap errors in Go?"
// Use fmt.Errorf with %w verb to wrap. This preserves the error chain.

func wrappingErrors() {
	fmt.Println("--- 3. Error Wrapping ---")

	err := processOrder(999)
	fmt.Printf("processOrder: %v\n", err)

	// Unwrap to get the original error
	unwrapped := errors.Unwrap(err)
	fmt.Printf("unwrapped: %v\n", unwrapped)

	// The error chain: processOrder -> fetchOrder -> NotFoundError
	// %w wraps, %v just formats (no wrapping, breaks the chain)
	fmt.Println()
}

func fetchOrder(id int) error {
	return &NotFoundError{ID: id, Resource: "Order"}
}

func processOrder(id int) error {
	err := fetchOrder(id)
	if err != nil {
		return fmt.Errorf("processOrder failed: %w", err) // wraps the error
	}
	return nil
}

// --- 4. Sentinel Errors ---
// Interview Q: "What are sentinel errors?"
// Package-level error values used for comparison. Convention: ErrXxx.

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

func sentinelErrors() {
	fmt.Println("--- 4. Sentinel Errors ---")

	err := getResource("secret")
	if errors.Is(err, ErrUnauthorized) {
		fmt.Println("Access denied - need authentication")
	}
	fmt.Printf("error: %v\n", err)

	// Common stdlib sentinels:
	// io.EOF, sql.ErrNoRows, context.Canceled, context.DeadlineExceeded
	fmt.Println()
}

func getResource(name string) error {
	return fmt.Errorf("getResource(%s): %w", name, ErrUnauthorized)
}

// --- 5. errors.Is & errors.As ---
// Interview Q: "What's the difference between errors.Is and errors.As?"
// errors.Is: checks if any error in the chain MATCHES a target value
// errors.As: checks if any error in the chain can be CAST to a target type

func errorsIsAs() {
	fmt.Println("--- 5. errors.Is & errors.As ---")

	// errors.Is - value comparison (for sentinel errors)
	err := processOrder(404)
	fmt.Printf("Is NotFoundError (direct)? %t\n", errors.Is(err, ErrNotFound))

	wrappedSentinel := fmt.Errorf("layer2: %w", fmt.Errorf("layer1: %w", ErrNotFound))
	fmt.Printf("Is NotFound (wrapped)? %t\n", errors.Is(wrappedSentinel, ErrNotFound))

	// errors.As - type assertion on error chain (for custom error types)
	var notFound *NotFoundError
	if errors.As(err, &notFound) {
		fmt.Printf("As NotFoundError: resource=%s, id=%d\n", notFound.Resource, notFound.ID)
	}

	// KEY: Don't use == for error comparison, use errors.Is
	// KEY: Don't use type assertion for errors, use errors.As
	// Both traverse the ENTIRE error chain (unwrapping recursively)

	fmt.Print("\n========== END ERROR HANDLING ==========")
}
