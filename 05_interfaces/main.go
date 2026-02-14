// ============================================================================
// TOPIC 05: INTERFACES & POLYMORPHISM
// Run: go run ./05_interfaces/
// ============================================================================
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Print("\n========== INTERFACES ==========\n")
	implicitSatisfaction()
	emptyInterface()
	typeAssertions()
	interfaceEmbedding()
	nilInterfaceGotcha()
	commonInterfaces()
}

// --- 1. Implicit Interface Satisfaction ---
// Interview Q: "How are interfaces implemented in Go?"
// Go interfaces are satisfied IMPLICITLY - no "implements" keyword.
// If a type has all the methods an interface requires, it satisfies it.

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func printShape(s Shape) {
	fmt.Printf("  Type=%T, Area=%.2f, Perimeter=%.2f\n", s, s.Area(), s.Perimeter())
}

func implicitSatisfaction() {
	fmt.Println("--- 1. Implicit Satisfaction ---")
	shapes := []Shape{Circle{5}, Rect{3, 4}}
	for _, s := range shapes {
		printShape(s) // polymorphism!
	}
	fmt.Println()
}

// --- 2. Empty Interface (any) ---
// Interview Q: "What is interface{} / any?"
// interface{} (or 'any' in Go 1.18+) is satisfied by ALL types.
// Used for generic containers, but loses type safety.

func emptyInterface() {
	fmt.Println("--- 2. Empty Interface (any) ---")
	var i interface{}
	i = 42
	fmt.Printf("int: %v (type: %T)\n", i, i)
	i = "hello"
	fmt.Printf("string: %v (type: %T)\n", i, i)
	i = []int{1, 2, 3}
	fmt.Printf("slice: %v (type: %T)\n", i, i)

	// any is just an alias for interface{} (Go 1.18+)
	var a any = 3.14
	fmt.Printf("any: %v (type: %T)\n", a, a)
	fmt.Println()
}

// --- 3. Type Assertions & Type Switch ---
// Interview Q: "How do you get the concrete type from an interface?"

func typeAssertions() {
	fmt.Println("--- 3. Type Assertions ---")
	var i interface{} = "hello"

	// Type assertion (will panic if wrong type without comma-ok)
	s := i.(string)
	fmt.Printf("assertion: %s\n", s)

	// Safe type assertion (comma-ok idiom)
	n, ok := i.(int)
	fmt.Printf("safe assertion: val=%d, ok=%t\n", n, ok)

	// Type switch
	values := []interface{}{42, "hello", 3.14, true, nil}
	for _, v := range values {
		switch val := v.(type) {
		case int:
			fmt.Printf("  int: %d\n", val)
		case string:
			fmt.Printf("  string: %q\n", val)
		case float64:
			fmt.Printf("  float64: %f\n", val)
		case bool:
			fmt.Printf("  bool: %t\n", val)
		case nil:
			fmt.Println("  nil")
		default:
			fmt.Printf("  unknown: %T\n", val)
		}
	}
	fmt.Println()
}

// --- 4. Interface Embedding ---
// Compose interfaces from smaller ones (Interface Segregation Principle)

type Reader interface {
	Read(p []byte) (n int, err error)
}
type Writer interface {
	Write(p []byte) (n int, err error)
}
type ReadWriter interface {
	Reader
	Writer
}

func interfaceEmbedding() {
	fmt.Println("--- 4. Interface Embedding ---")
	fmt.Println("  io.ReadWriter = io.Reader + io.Writer")
	fmt.Println("  Keep interfaces small (1-3 methods)")
	fmt.Println("  'The bigger the interface, the weaker the abstraction' - Rob Pike")
	fmt.Println()
}

// --- 5. NIL INTERFACE GOTCHA (CRITICAL!) ---
// Interview Q: "When is an interface nil?"
// An interface is nil ONLY when BOTH its type AND value are nil.
// An interface holding a nil pointer is NOT nil!

func nilInterfaceGotcha() {
	fmt.Println("--- 5. Nil Interface Gotcha ---")

	// Case 1: truly nil interface
	var i interface{}
	fmt.Printf("var i interface{}: i==nil? %t\n", i == nil) // true

	// Case 2: interface holding a nil pointer (NOT nil!)
	var p *int = nil
	var j interface{} = p
	fmt.Printf("interface holding nil *int: j==nil? %t\n", j == nil) // false!
	// j has type=*int, value=nil -> the interface itself is NOT nil

	// This is the #1 interface gotcha in Go interviews.
	// Practical impact:
	// func doSomething() error {
	//     var err *MyError = nil
	//     return err  // returns non-nil error interface!
	// }
	// Fix: return nil explicitly, not a typed nil pointer.

	fmt.Println()
}

// --- 6. Common Standard Library Interfaces ---

type MyError struct{ msg string }

func (e *MyError) Error() string { return e.msg }

type Person struct {
	Name string
	Age  int
}

func (p Person) String() string { return fmt.Sprintf("%s (age %d)", p.Name, p.Age) }

func commonInterfaces() {
	fmt.Println("--- 6. Common Interfaces ---")
	// error interface: Error() string
	var err error = &MyError{"something failed"}
	fmt.Printf("error: %v\n", err)

	// fmt.Stringer: String() string (like toString in Java)
	p := Person{"Alice", 30}
	fmt.Printf("Stringer: %v\n", p)

	// Other key interfaces:
	// io.Reader: Read(p []byte) (n int, err error)
	// io.Writer: Write(p []byte) (n int, err error)
	// sort.Interface: Len(), Less(i,j), Swap(i,j)
	// json.Marshaler: MarshalJSON() ([]byte, error)
	// http.Handler: ServeHTTP(ResponseWriter, *Request)

	fmt.Print("\n========== END INTERFACES ==========")
}
