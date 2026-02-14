// ============================================================================
// TOPIC 03: DATA STRUCTURES
// Run: go run ./03_data_structures/
// ============================================================================
// Covers: arrays, slices (internals, append, capacity), maps, structs,
//         embedding, make vs new
// ============================================================================

package main

import "fmt"

func main() {
	fmt.Print("\n========== DATA STRUCTURES ==========\n")

	arraysDemo()
	slicesDemo()
	sliceInternals()
	mapsDemo()
	structsDemo()
	embeddingDemo()
	makeVsNew()
}

// ============================================================================
// 1. ARRAYS
// ============================================================================
// Interview Q: "What is the difference between arrays and slices?"
// Arrays: FIXED size, value type (copied on assignment), size is part of type
// [3]int and [4]int are DIFFERENT types

func arraysDemo() {
	fmt.Println("--- 1. Arrays ---")

	// Declaration
	var a [5]int                  // zero-valued: [0 0 0 0 0]
	b := [3]int{1, 2, 3}          // literal
	c := [...]int{10, 20, 30, 40} // compiler counts: [4]int
	d := [5]int{0: 1, 4: 5}       // indexed: [1 0 0 0 5]

	fmt.Printf("a: %v (len=%d)\n", a, len(a))
	fmt.Printf("b: %v\n", b)
	fmt.Printf("c: %v (type: [%d]int)\n", c, len(c))
	fmt.Printf("d: %v\n", d)

	// Arrays are VALUE TYPES - assignment copies!
	original := [3]int{1, 2, 3}
	copied := original
	copied[0] = 999
	fmt.Printf("original: %v (not affected by copy)\n", original)
	fmt.Printf("copied:   %v\n", copied)

	// Arrays are comparable (slices are NOT)
	x := [3]int{1, 2, 3}
	y := [3]int{1, 2, 3}
	fmt.Printf("x == y: %t\n", x == y)
	fmt.Println()
}

// ============================================================================
// 2. SLICES
// ============================================================================
// Interview Q: "Explain slice internals"
// A slice is a descriptor with three fields:
//   - pointer to underlying array
//   - length (number of elements)
//   - capacity (max elements before reallocation)
// Slices are REFERENCE TYPES (sort of - they share the backing array)

func slicesDemo() {
	fmt.Println("--- 2. Slices ---")

	// Creation
	var s1 []int               // nil slice (len=0, cap=0)
	s2 := []int{}              // empty slice (len=0, cap=0, NOT nil)
	s3 := []int{1, 2, 3, 4, 5} // literal
	s4 := make([]int, 5)       // len=5, cap=5, zero-valued
	s5 := make([]int, 3, 10)   // len=3, cap=10

	fmt.Printf("nil slice:   %v (nil=%t, len=%d, cap=%d)\n", s1, s1 == nil, len(s1), cap(s1))
	fmt.Printf("empty slice: %v (nil=%t, len=%d, cap=%d)\n", s2, s2 == nil, len(s2), cap(s2))
	fmt.Printf("literal:     %v (len=%d, cap=%d)\n", s3, len(s3), cap(s3))
	fmt.Printf("make(5):     %v (len=%d, cap=%d)\n", s4, len(s4), cap(s4))
	fmt.Printf("make(3,10):  %v (len=%d, cap=%d)\n", s5, len(s5), cap(s5))

	// KEY: nil slice vs empty slice
	// nil slice: var s []int          -> s == nil is true
	// empty slice: s := []int{}       -> s == nil is false
	// Both have len=0, cap=0
	// For JSON: nil encodes as 'null', empty encodes as '[]'

	// Slicing
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("\nnumbers: %v\n", numbers)
	fmt.Printf("numbers[2:5]:  %v\n", numbers[2:5]) // [2 3 4]
	fmt.Printf("numbers[:3]:   %v\n", numbers[:3])  // [0 1 2]
	fmt.Printf("numbers[7:]:   %v\n", numbers[7:])  // [7 8 9]

	// Three-index slice (limits capacity) - [low:high:max]
	limited := numbers[2:5:6]
	fmt.Printf("numbers[2:5:6]: %v (len=%d, cap=%d)\n", limited, len(limited), cap(limited))

	// Append
	s := []int{1, 2, 3}
	s = append(s, 4)       // append single
	s = append(s, 5, 6, 7) // append multiple
	other := []int{8, 9, 10}
	s = append(s, other...) // append slice (unpack with ...)
	fmt.Printf("\nappended: %v\n", s)

	// Copy
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copied := copy(dst, src) // returns number of elements copied
	fmt.Printf("copy: src=%v, dst=%v, copied=%d\n", src, dst, copied)

	// Delete element (no built-in delete for slices)
	s = []int{1, 2, 3, 4, 5}
	i := 2 // delete index 2
	s = append(s[:i], s[i+1:]...)
	fmt.Printf("delete index 2: %v\n", s)
	fmt.Println()
}

// ============================================================================
// 3. SLICE INTERNALS (CRITICAL FOR INTERVIEWS)
// ============================================================================
// Interview Q: "What happens when you append to a slice and it exceeds capacity?"
// When len == cap, append allocates a new, larger backing array and copies.
// Old references still point to the old array!

func sliceInternals() {
	fmt.Println("--- 3. Slice Internals ---")

	// Capacity growth
	s := make([]int, 0)
	prevCap := cap(s)
	for i := 0; i < 20; i++ {
		s = append(s, i)
		if cap(s) != prevCap {
			fmt.Printf("  len=%2d cap changed: %2d -> %2d\n", len(s), prevCap, cap(s))
			prevCap = cap(s)
		}
	}
	// Growth strategy: roughly doubles for small slices, grows by ~25% for large

	// GOTCHA: Slices share backing arrays!
	fmt.Print("\nBacking array sharing:")
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3] // [2, 3] - shares memory with original!
	sub[0] = 999
	fmt.Printf("  original: %v (modified via sub!)\n", original)
	fmt.Printf("  sub:      %v\n", sub)

	// GOTCHA: append through a sub-slice can overwrite original!
	original = []int{1, 2, 3, 4, 5}
	sub = original[1:3] // [2, 3], cap=4 (room to append without realloc)
	sub = append(sub, 999)
	fmt.Printf("  original after sub append: %v (index 3 overwritten!)\n", original)
	fmt.Printf("  sub after append: %v\n", sub)

	// FIX: Use full slice expression to limit capacity
	original = []int{1, 2, 3, 4, 5}
	sub = original[1:3:3] // cap=2, forces new allocation on append
	sub = append(sub, 999)
	fmt.Printf("  original (protected): %v\n", original)
	fmt.Printf("  sub (new backing):    %v\n", sub)

	fmt.Println()
}

// ============================================================================
// 4. MAPS
// ============================================================================
// Interview Q: "Are maps safe for concurrent use?"
// NO! Maps are NOT goroutine-safe. Use sync.RWMutex or sync.Map.

func mapsDemo() {
	fmt.Println("--- 4. Maps ---")

	// Creation
	m1 := map[string]int{
		"alice": 30,
		"bob":   25,
	}
	m2 := make(map[string]int) // empty, non-nil map
	m2["charlie"] = 35

	fmt.Printf("m1: %v\n", m1)
	fmt.Printf("m2: %v\n", m2)

	// Check if key exists (comma-ok idiom)
	val, ok := m1["alice"]
	fmt.Printf("alice: val=%d, exists=%t\n", val, ok)

	val, ok = m1["dave"]
	fmt.Printf("dave: val=%d, exists=%t (zero value if missing)\n", val, ok)

	// Delete
	delete(m1, "bob")
	fmt.Printf("after delete 'bob': %v\n", m1)

	// Iteration order is RANDOM (by design!)
	m := map[int]string{1: "a", 2: "b", 3: "c", 4: "d"}
	fmt.Print("iteration (random order): ")
	for k, v := range m {
		fmt.Printf("%d=%s ", k, v)
	}
	fmt.Println()

	// GOTCHA: nil map
	// var m3 map[string]int  // nil
	// m3["key"] = 1          // PANIC! assignment to entry in nil map
	// _ = m3["key"]          // OK! returns zero value (0)
	// delete(m3, "key")      // OK! no-op on nil map

	// Maps are reference types - passed by reference
	m4 := map[string]int{"x": 1}
	modifyMap(m4)
	fmt.Printf("after modifyMap: %v\n", m4)

	// Map with slice values (common pattern)
	graph := make(map[string][]string)
	graph["A"] = append(graph["A"], "B", "C")
	graph["B"] = append(graph["B"], "D")
	fmt.Printf("graph: %v\n", graph)

	fmt.Println()
}

func modifyMap(m map[string]int) {
	m["x"] = 100 // modifies the original
	m["y"] = 200
}

// ============================================================================
// 5. STRUCTS
// ============================================================================
// Interview Q: "Are structs value types or reference types?"
// Value types! Assignment copies the entire struct.

type Person struct {
	Name    string
	Age     int
	Address // embedded struct (promoted fields)
}

type Address struct {
	City    string
	Country string
}

// Constructor pattern (Go has no constructors)
func NewPerson(name string, age int) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}

func structsDemo() {
	fmt.Println("--- 5. Structs ---")

	// Creation
	p1 := Person{Name: "Alice", Age: 30}
	p2 := Person{"Bob", 25, Address{"NYC", "US"}} // positional (fragile, avoid)
	p3 := &Person{Name: "Charlie", Age: 35}       // pointer
	p4 := NewPerson("Diana", 28)                  // constructor pattern

	fmt.Printf("p1: %+v\n", p1)
	fmt.Printf("p2: %+v\n", p2)
	fmt.Printf("p3: %+v (pointer)\n", p3)
	fmt.Printf("p4: %+v (constructor)\n", p4)

	// Value type - assignment copies
	p5 := p1
	p5.Name = "Modified"
	fmt.Printf("p1.Name=%s (unchanged), p5.Name=%s\n", p1.Name, p5.Name)

	// Struct comparison - comparable if all fields are comparable
	a := struct{ X int }{1}
	b := struct{ X int }{1}
	fmt.Printf("struct comparison: %t\n", a == b)

	// Anonymous struct (useful for tests, one-off data)
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("anonymous struct: %+v\n", config)

	// Struct tags (used by encoding/json, database/sql, etc.)
	// type User struct {
	//     Name  string `json:"name" db:"user_name"`
	//     Email string `json:"email,omitempty"`
	//     Age   int    `json:"-"` // excluded from JSON
	// }

	fmt.Println()
}

// ============================================================================
// 6. STRUCT EMBEDDING (Composition over Inheritance)
// ============================================================================
// Interview Q: "Does Go support inheritance?"
// NO! Go uses COMPOSITION via embedding. Embedded fields are "promoted"
// to the outer struct - you can access them directly.

type Animal struct {
	Name string
}

func (a Animal) Speak() string {
	return fmt.Sprintf("%s makes a sound", a.Name)
}

type Dog struct {
	Animal // embedded - Dog "has an" Animal
	Breed  string
}

// Dog can override Animal's methods
func (d Dog) Speak() string {
	return fmt.Sprintf("%s barks! (breed: %s)", d.Name, d.Breed)
}

func embeddingDemo() {
	fmt.Println("--- 6. Struct Embedding ---")

	d := Dog{
		Animal: Animal{Name: "Rex"},
		Breed:  "Labrador",
	}

	// Promoted field access
	fmt.Printf("d.Name: %s (promoted from Animal)\n", d.Name)
	fmt.Printf("d.Animal.Name: %s (explicit access)\n", d.Animal.Name)

	// Method promotion
	fmt.Printf("d.Speak(): %s\n", d.Speak())
	fmt.Printf("d.Animal.Speak(): %s\n", d.Animal.Speak())

	// KEY: This is NOT inheritance - it's composition with syntactic sugar
	// Dog does NOT "extend" Animal. Dog HAS an Animal.
	fmt.Println()
}

// ============================================================================
// 7. MAKE vs NEW
// ============================================================================
// Interview Q: "What is the difference between make and new?"
// new(T)  -> allocates memory, returns *T (pointer to zero value)
// make(T) -> initializes slices, maps, channels only. Returns T (not pointer)

func makeVsNew() {
	fmt.Println("--- 7. Make vs New ---")

	// new - allocates zeroed memory, returns pointer
	p := new(int) // *int, points to 0
	*p = 42
	fmt.Printf("new(int): %d\n", *p)

	ps := new([]int) // *[]int, points to nil slice
	fmt.Printf("new([]int): %v (nil=%t)\n", *ps, *ps == nil)

	// make - initializes the internal data structure
	s := make([]int, 5, 10)   // initialized slice
	m := make(map[string]int) // initialized map (ready to use!)
	ch := make(chan int, 1)   // initialized buffered channel

	fmt.Printf("make([]int, 5, 10): len=%d, cap=%d\n", len(s), cap(s))
	fmt.Printf("make(map): nil=%t\n", m == nil)
	fmt.Printf("make(chan): %v\n", ch)

	// Summary:
	// | Feature    | new(T)        | make(T)              |
	// |------------|---------------|----------------------|
	// | Returns    | *T            | T                    |
	// | Types      | any type      | slice, map, chan only |
	// | State      | zero value    | initialized          |
	// | Use case   | rare          | common               |

	fmt.Print("\n========== END DATA STRUCTURES ==========")
}
