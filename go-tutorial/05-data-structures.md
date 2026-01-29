# PHASE 5 — Data Structures

Go provides a few core data structures that are designed to be efficient and simple. Understanding how they work with memory is key to writing good Go code.

### Arrays
Arrays have a fixed size. The size is part of the type.
```go
var a [5]int // a is an array of 5 integers
```
Arrays are rarely used directly in Go because their size cannot change.

### Slices
Slices are the "dynamic arrays" of Go. They are much more flexible and are used everywhere.
```go
nums := []int{1, 2, 3}
nums = append(nums, 4) // adds 4 to the slice
```
A slice is actually a "window" into an underlying array. It has a length and a capacity.

### Maps
Maps are key-value pairs (like dictionaries or hash tables).
```go
ages := make(map[string]int)
ages["Alice"] = 25
val, ok := ages["Bob"] // ok is false if "Bob" is not in the map
```

### Strings and Runes
In Go, a `string` is a read-only slice of bytes. 
- A `byte` is an alias for `uint8`.
- A `rune` is an alias for `int32` and represents a Unicode code point.

```go
s := "Hello"
r := []rune(s) // Convert string to a slice of runes for Unicode safety
```

### Why does this exist?
Slices exist to provide a high-performance way to handle sequences of data without the overhead of constantly reallocating memory.

### Why is it done this way?
Go maps are not safe for concurrent use by default. If two goroutines try to write to a map at the same time, the program will crash. This is intentional—adding "locking" to every map would make the language slower for everyone. If you need concurrency, you must manage it yourself (which we will learn in Phase 10).

### Why does this matter in real systems?
Understanding the difference between length and capacity in a slice can prevent your program from wasting memory. In a system processing millions of requests, being mindful of memory allocations is the difference between a fast app and one that triggers the Garbage Collector constantly.

### Iterating with `range`
The `range` keyword is the idiomatic way to loop over slices and maps.
```go
for index, value := range nums {
    fmt.Printf("Index %d has value %d\n", index, value)
}
```
If you don't need the index, use the blank identifier: `for _, value := range nums`.

```