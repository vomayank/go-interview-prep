// ============================================================================
// TOPIC 01: GO FUNDAMENTALS
// Run: go run ./01_fundamentals/
// ============================================================================
// Covers: types, zero values, type inference, constants, iota, control flow,
//         type conversions, init() function, blank identifier
// ============================================================================

package main

import "fmt"

// ============================================================================
// INIT FUNCTION
// ============================================================================
// init() runs BEFORE main(). Every file can have multiple init() functions.
// They run in the order they appear. Used for setup/validation.
// Common interview Q: "What runs first, init() or main()?" -> init()

func init() {
	fmt.Println("[init] This runs BEFORE main()")
}

// You can have multiple init() in the same file
func init() {
	fmt.Println("[init] Second init() also runs before main()")
}

func main() {
	fmt.Print("\n========== GO FUNDAMENTALS ==========\n")

	basicTypes()
	zeroValues()
	typeInference()
	constants()
	iotaDemo()
	controlFlow()
	typeConversions()
	blankIdentifier()
}

// ============================================================================
// 1. BASIC TYPES
// ============================================================================
// Interview Q: "What are the basic types in Go?"
// Go is STATICALLY TYPED - every variable has a type at compile time.

func basicTypes() {
	fmt.Println("--- 1. Basic Types ---")

	// Boolean
	var b bool = true
	fmt.Printf("bool:       %v (size: 1 byte)\n", b)

	// Integers - signed
	var i int = 42          // platform-dependent: 32 or 64 bit
	var i8 int8 = 127       // -128 to 127
	var i16 int16 = 32767   // -32768 to 32767
	var i32 int32 = 100     // also called 'rune' (Unicode code point)
	var i64 int64 = 100_000 // underscores for readability (Go 1.13+)
	fmt.Printf("int:        %d\n", i)
	fmt.Printf("int8:       %d (max: 127)\n", i8)
	fmt.Printf("int16:      %d\n", i16)
	fmt.Printf("int32/rune: %d\n", i32)
	fmt.Printf("int64:      %d\n", i64)

	// Integers - unsigned
	var u uint = 42
	var u8 uint8 = 255 // also called 'byte'
	fmt.Printf("uint:       %d\n", u)
	fmt.Printf("uint8/byte: %d (max: 255)\n", u8)

	// Floating point
	var f32 float32 = 3.14
	var f64 float64 = 3.141592653589793 // default for float literals
	fmt.Printf("float32:    %f\n", f32)
	fmt.Printf("float64:    %.15f\n", f64)

	// Complex numbers
	var c complex128 = complex(3, 4)
	fmt.Printf("complex:    %v (real: %f, imag: %f)\n", c, real(c), imag(c))

	// String - immutable sequence of bytes (UTF-8 encoded)
	var s string = "Hello, Go!"
	fmt.Printf("string:     %s (len in bytes: %d)\n", s, len(s))

	// Rune vs Byte
	// Interview Q: "What is a rune in Go?"
	// rune = int32, represents a Unicode code point
	// byte = uint8, represents a single byte
	emoji := "Hello, 🌍"
	fmt.Printf("string:     %s\n", emoji)
	fmt.Printf("  len (bytes): %d\n", len(emoji))         // counts bytes
	fmt.Printf("  len (runes): %d\n", len([]rune(emoji))) // counts characters
	fmt.Println()
}

// ============================================================================
// 2. ZERO VALUES
// ============================================================================
// Interview Q: "What are zero values in Go?"
// Every type has a zero value. Variables declared without initialization
// get their zero value. This is a key Go design decision - no uninitialized memory.

func zeroValues() {
	fmt.Println("--- 2. Zero Values ---")

	var i int         // 0
	var f float64     // 0.0
	var b bool        // false
	var s string      // "" (empty string)
	var p *int        // nil
	var sl []int      // nil (but usable! len=0, cap=0)
	var m map[int]int // nil (NOT usable for writes - will panic)
	var fn func()     // nil
	var ch chan int   // nil

	fmt.Printf("int:     %d\n", i)
	fmt.Printf("float:   %f\n", f)
	fmt.Printf("bool:    %t\n", b)
	fmt.Printf("string:  %q\n", s)
	fmt.Printf("pointer: %v\n", p)
	fmt.Printf("slice:   %v (nil? %t, len: %d)\n", sl, sl == nil, len(sl))
	fmt.Printf("map:     %v (nil? %t)\n", m, m == nil)
	fmt.Printf("func:    nil? %t\n", fn == nil) // zero value is nil
	fmt.Printf("chan:    nil? %t\n", ch == nil)

	// KEY GOTCHA: nil slice is fine for reads, nil map panics on write
	// sl = append(sl, 1) // works fine!
	// m[1] = 1           // PANIC: assignment to entry in nil map
	fmt.Println()
}

// ============================================================================
// 3. TYPE INFERENCE & SHORT DECLARATION
// ============================================================================
// Interview Q: "What is the := operator?"
// := is short variable declaration. Can only be used inside functions.
// The type is inferred from the right-hand side.

func typeInference() {
	fmt.Println("--- 3. Type Inference ---")

	// Long form
	var x int = 10

	// Short declaration (type inferred)
	y := 20             // int
	pi := 3.14          // float64 (default for float literals)
	name := "Go"        // string
	active := true      // bool
	nums := []int{1, 2} // []int

	fmt.Printf("x=%d, y=%d, pi=%f, name=%s, active=%t, nums=%v\n",
		x, y, pi, name, active, nums)

	// IMPORTANT: := creates NEW variable. Inside a new scope, it shadows!
	outer := "outer"
	{
		outer := "inner" // this is a NEW variable, shadows the outer one
		fmt.Printf("Inside block: %s\n", outer)
	}
	fmt.Printf("Outside block: %s\n", outer) // still "outer"

	// Multiple assignment with :=
	// At least ONE variable on the left must be NEW
	a, b := 1, 2
	b, c := 3, 4 // b is reassigned, c is new -- this is valid
	fmt.Printf("a=%d, b=%d, c=%d\n", a, b, c)
	fmt.Println()
}

// ============================================================================
// 4. CONSTANTS
// ============================================================================
// Interview Q: "How do constants work in Go?"
// Constants are computed at COMPILE TIME. They are untyped by default,
// which gives them higher precision and flexibility.

func constants() {
	fmt.Println("--- 4. Constants ---")

	const pi = 3.14159265358979323846 // untyped constant - full precision
	const e float64 = 2.71828         // typed constant

	// Untyped constants can be used in any compatible expression
	const big = 1 << 100 // this is fine as untyped constant
	// var x int = big    // would fail: overflows int
	// But we can use it in float math:
	fmt.Printf("big / 1e30 = %g\n", float64(big)/1e30)

	// Constant group
	const (
		statusOK       = 200
		statusNotFound = 404
		statusError    = 500
	)
	fmt.Printf("HTTP: %d, %d, %d\n", statusOK, statusNotFound, statusError)
	fmt.Println()
}

// ============================================================================
// 5. IOTA
// ============================================================================
// Interview Q: "What is iota in Go?"
// iota is a compile-time constant generator. Starts at 0, increments by 1
// for each constant in a const block. Resets to 0 at each new const block.

type Weekday int
type ByteSize float64

const (
	Sunday    Weekday = iota // 0
	Monday                   // 1 (iota increments automatically)
	Tuesday                  // 2
	Wednesday                // 3
	Thursday                 // 4
	Friday                   // 5
	Saturday                 // 6
)

// Iota with expressions - powerful pattern for bit flags
const (
	Read    = 1 << iota // 1 (1 << 0)
	Write               // 2 (1 << 1)
	Execute             // 4 (1 << 2)
)

// Iota for byte sizes - classic Go example
const (
	_           = iota             // skip 0
	KB ByteSize = 1 << (10 * iota) // 1 << 10
	MB                             // 1 << 20
	GB                             // 1 << 30
	TB                             // 1 << 40
)

func iotaDemo() {
	fmt.Println("--- 5. Iota ---")
	fmt.Printf("Days: Sun=%d, Mon=%d, Sat=%d\n", Sunday, Monday, Saturday)
	fmt.Printf("Permissions: R=%d, W=%d, X=%d, RWX=%d\n", Read, Write, Execute, Read|Write|Execute)
	fmt.Printf("Sizes: KB=%.0f, MB=%.0f, GB=%.0f\n", float64(KB), float64(MB), float64(GB))
	fmt.Println()
}

// ============================================================================
// 6. CONTROL FLOW
// ============================================================================
// Interview Q: "What loop constructs does Go have?"
// Go has ONLY 'for'. No while, do-while. for IS the while loop.

func controlFlow() {
	fmt.Println("--- 6. Control Flow ---")

	// --- IF ---
	// Can have init statement (scoped to if/else block)
	if x := 42; x > 40 {
		fmt.Printf("if with init: x=%d > 40\n", x)
	}
	// x is NOT accessible here

	// --- FOR (the only loop) ---
	// Classic C-style for
	for i := 0; i < 3; i++ {
		fmt.Printf("classic for: %d ", i)
	}
	fmt.Println()

	// While-style (condition only)
	n := 5
	for n > 0 {
		n--
	}
	fmt.Printf("while-style: n=%d\n", n)

	// Infinite loop
	// for { break } // use break to exit

	// Range over slice
	fruits := []string{"apple", "banana", "cherry"}
	for i, v := range fruits {
		fmt.Printf("range: [%d]=%s ", i, v)
	}
	fmt.Println()

	// Range over string (iterates runes, not bytes!)
	for i, r := range "Go🚀" {
		fmt.Printf("  byte_offset=%d rune=%c\n", i, r)
	}

	// Range over map
	ages := map[string]int{"Alice": 30, "Bob": 25}
	for k, v := range ages {
		fmt.Printf("map: %s=%d ", k, v)
	}
	fmt.Println()

	// --- SWITCH ---
	// No 'break' needed (implicit). Use 'fallthrough' to fall through.
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("switch: Start of the week")
		// fallthrough // uncomment to also execute next case
	case "Friday":
		fmt.Println("switch: End of the week")
	default:
		fmt.Println("switch: Midweek")
	}

	// Switch without expression (cleaner than if-else chains)
	score := 85
	switch {
	case score >= 90:
		fmt.Println("Grade: A")
	case score >= 80:
		fmt.Println("Grade: B")
	case score >= 70:
		fmt.Println("Grade: C")
	default:
		fmt.Println("Grade: F")
	}

	// Switch on type (type switch)
	var val interface{} = "hello"
	switch v := val.(type) {
	case int:
		fmt.Printf("type switch: int %d\n", v)
	case string:
		fmt.Printf("type switch: string %q\n", v)
	default:
		fmt.Printf("type switch: unknown %T\n", v)
	}
	fmt.Println()
}

// ============================================================================
// 7. TYPE CONVERSIONS
// ============================================================================
// Interview Q: "Does Go have type casting?"
// No! Go has TYPE CONVERSIONS, not casting. They are explicit, never implicit.

func typeConversions() {
	fmt.Println("--- 7. Type Conversions ---")

	// Numeric conversions must be explicit
	var i int = 42
	var f float64 = float64(i)
	var u uint = uint(f)
	fmt.Printf("int->float64->uint: %d -> %f -> %d\n", i, f, u)

	// String <-> []byte
	s := "Hello"
	b := []byte(s)  // string to byte slice (copy!)
	s2 := string(b) // byte slice to string (copy!)
	fmt.Printf("string -> []byte -> string: %s -> %v -> %s\n", s, b, s2)

	// String <-> []rune
	r := []rune("Hello 🌍")
	fmt.Printf("[]rune: %v (len=%d)\n", r, len(r))

	// int to string: use fmt.Sprintf or strconv
	// string(65) gives "A" (the character), NOT "65"!
	fmt.Printf("string(65) = %q (it's the character, not the number!)\n", string(rune(65)))
	fmt.Println()
}

// ============================================================================
// 8. BLANK IDENTIFIER
// ============================================================================
// Interview Q: "What is the blank identifier _ in Go?"
// _ discards a value. Used to ignore return values or force import side effects.

func blankIdentifier() {
	fmt.Println("--- 8. Blank Identifier ---")

	// Ignore a return value
	m := map[string]int{"a": 1}
	_, exists := m["a"]
	fmt.Printf("exists: %t\n", exists)

	// Ignore loop index
	nums := []int{10, 20, 30}
	for _, v := range nums {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// Import for side effects only:
	// import _ "net/http/pprof"  // registers HTTP handlers in init()

	fmt.Print("\n========== END FUNDAMENTALS ==========")
}
