# Go Interview Prep

Comprehensive, hands-on Go interview preparation with **14 runnable topics** covering everything from basics to advanced concurrency patterns. Each file is self-contained with interview Q&A embedded as comments.

## Getting Started

```bash
git clone https://github.com/vomayank/go-interview-prep.git
cd go-interview-prep

# Run any topic
go run ./01_fundamentals/

# Run all topics
for dir in 01_fundamentals 02_functions 03_data_structures 04_pointers 05_interfaces \
  06_error_handling 07_goroutines 08_channels 09_sync 10_context 11_generics \
  13_patterns 14_gotchas; do
  echo "=== $dir ===" && go run ./$dir/
done

# Run tests and benchmarks
go test -v ./12_testing/
go test -bench=. -benchmem ./12_testing/

# Detect race conditions
go run -race ./07_goroutines/

# See escape analysis
go build -gcflags="-m" ./04_pointers/
```

## Topics

| # | Topic | Key Concepts |
|---|-------|-------------|
| 01 | **Fundamentals** | Types, zero values, constants, iota, control flow, `init()` |
| 02 | **Functions** | Closures, variadic, named returns, defer (LIFO), panic/recover, value vs pointer receivers |
| 03 | **Data Structures** | Arrays vs slices (backing array), maps, structs, embedding, `make` vs `new` |
| 04 | **Pointers** | Pass-by-value, nil pointers, stack vs heap, escape analysis |
| 05 | **Interfaces** | Implicit satisfaction, empty interface, type assertion/switch, nil interface gotcha |
| 06 | **Error Handling** | Custom errors, wrapping (`%w`), sentinel errors, `errors.Is`/`errors.As` |
| 07 | **Goroutines** | Goroutine vs thread, race conditions, closure capture, leak prevention |
| 08 | **Channels** | Buffered vs unbuffered, directional, `select`, nil channels, deadlocks |
| 09 | **Sync** | `Mutex`/`RWMutex`, `WaitGroup`, `Once`, `sync.Map`, `atomic`, `sync.Pool` |
| 10 | **Context** | `WithCancel`, `WithTimeout`, `WithValue`, cancellation propagation |
| 11 | **Generics** | Type parameters, constraints, generic functions and types |
| 12 | **Testing** | Table-driven tests, subtests, benchmarks, example functions |
| 13 | **Patterns** | Worker pool, fan-in/fan-out, pipeline, rate limiting, semaphore |
| 14 | **Gotchas** | Slice append traps, nil interface, variable shadowing, defer tricks |

## Top 30 Interview Questions (Quick Reference)

### Basics
1. **What are zero values?** Every type has a default: `int=0`, `string=""`, `bool=false`, `pointer/slice/map/chan/func=nil`
2. **`:=` vs `var`?** `:=` is short declaration (inside functions only, type inferred). `var` works everywhere.
3. **`rune` vs `byte`?** `rune=int32` (Unicode codepoint), `byte=uint8`. `len(string)` counts bytes, not characters.
4. **Does Go have classes?** No. Structs + methods + interfaces. Composition over inheritance via embedding.

### Slices and Maps
5. **Array vs slice?** Array: fixed size, value type, size is part of type. Slice: dynamic, reference to backing array (ptr+len+cap).
6. **What happens on `append` beyond capacity?** New backing array allocated (~2x for small, ~1.25x for large), elements copied.
7. **nil map gotcha?** Read returns zero value. Write panics. Always `make(map)` before writing.
8. **Are maps thread-safe?** No. Use `sync.RWMutex` or `sync.Map`.

### Functions and Methods
9. **Value vs pointer receiver?** Value: copy (can't modify). Pointer: original (can modify). Be consistent per type.
10. **How does `defer` work?** LIFO order. Args evaluated immediately. Runs when function returns. Can modify named returns.
11. **`panic` vs `error`?** `error` for expected failures. `panic` for bugs/impossible states. `recover` only in deferred functions.

### Interfaces
12. **How are interfaces satisfied?** Implicitly. No `implements` keyword. If type has all methods, it satisfies the interface.
13. **nil interface gotcha?** Interface is nil only when BOTH type and value are nil. `var err *MyError = nil; return err` returns non-nil error!
14. **empty interface?** `interface{}` / `any` -- satisfied by all types. Used for generic containers.

### Concurrency
15. **Goroutine vs thread?** Goroutine: ~2KB stack (growable), Go scheduler, ~1us creation. Thread: ~1MB fixed, OS scheduler.
16. **Buffered vs unbuffered channel?** Unbuffered: synchronous (send blocks until receive). Buffered: async until buffer full.
17. **What is `select`?** Waits on multiple channel ops. Random choice if multiple ready. `default` for non-blocking.
18. **How to detect races?** `go run -race ./` or `go test -race ./`
19. **Mutex vs channel?** Mutex: protect shared state. Channel: communicate between goroutines. Prefer channels.
20. **What causes goroutine leak?** Blocked on channel/lock that never resolves. Fix: context cancellation, timeouts, done channels.

### Error Handling
21. **`errors.Is` vs `errors.As`?** `Is`: value match through chain. `As`: type match through chain. Both unwrap recursively.
22. **How to wrap errors?** `fmt.Errorf("context: %w", err)`. `%w` wraps (preserves chain), `%v` just formats.

### Memory and Internals
23. **Pass by value or reference?** Always value. But slices/maps/channels contain internal pointers (look like reference).
24. **Stack vs heap?** Compiler decides via escape analysis. Returned pointers escape to heap. `go build -gcflags="-m"` to check.
25. **Does Go have GC?** Yes, tri-color mark-and-sweep concurrent GC. No manual memory management.

### Advanced
26. **What is `context`?** Carries deadlines, cancellation, request-scoped values across API boundaries. First param convention.
27. **Explain generics.** Type parameters in `[T constraint]`. Constraints are interfaces. `any`, `comparable` built-in.
28. **What is `init()`?** Runs before `main()`. Multiple per file. Used for initialization. Runs in dependency order.
29. **`make` vs `new`?** `make`: initializes slice/map/chan, returns T. `new`: allocates zeroed memory, returns *T.
30. **How to test in Go?** `_test.go` files. Table-driven tests. `t.Run` for subtests. `BenchmarkXxx` for perf.

## Key Differences

| Concept | A | B |
|---------|---|---|
| **Array vs Slice** | Fixed size, value type, `[N]T` | Dynamic, reference, `[]T` |
| **`make` vs `new`** | Initializes (slice/map/chan), returns `T` | Zeroes memory (any type), returns `*T` |
| **Goroutine vs Thread** | ~2KB, M:N scheduling, cheap | ~1MB, 1:1 OS, expensive |
| **Mutex vs Channel** | Protect shared state | Communicate data |
| **Buffered vs Unbuffered** | Async (up to capacity) | Synchronous handshake |
| **`errors.Is` vs `errors.As`** | Value comparison | Type assertion |
| **`panic` vs `error`** | Unrecoverable bugs | Expected failures |
| **Value vs Pointer receiver** | Copy, safe concurrent | Original, can modify |

## Requirements

- Go 1.21+ (for `cmp.Ordered` in generics topic)

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

[MIT](LICENSE)
