# PHASE 7 — Interfaces

Interfaces are Go's most powerful abstraction. They allow you to define behavior without worrying about the underlying implementation.

### What is an Interface?
An interface is a set of method signatures.
```go
type Shape interface {
    Area() float64
}
```

### Implicit Implementation
Unlike Java or C#, you don't say `class Circle implements Shape`. If a struct has an `Area()` method that returns a `float64`, it **automatically** implements the `Shape` interface.
```go
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 3.14 * c.Radius * c.Radius
}

// Circle now satisfies the Shape interface.
```

### The Empty Interface (`interface{}` or `any`)
An interface with no methods is satisfied by any type.
```go
var x any
x = 10
x = "Hello"
```
*Note: Use `any` sparingly. It bypasses Go's type safety.*

### Type Assertions
If you have an interface and need to get the underlying concrete type:
```go
s, ok := val.(string) // ok is true if val is actually a string
```

### Why does this exist?
Interfaces exist to decouple code. A function that takes a `Shape` doesn't care if it's a `Circle`, a `Square`, or a `Triangle`. It only cares that it can call `.Area()`.

### Why is it done this way?
Implicit implementation makes interfaces incredibly flexible. You can define an interface in **your** code that is satisfied by a type in **someone else's** library, even if they didn't know your interface existed.

### Why does this matter in real systems?
Testing. If your code depends on an interface (like `Database`) instead of a concrete struct, you can easily swap the real database for a "mock" database during tests. This is the key to building testable, modular systems.

### Interface Design Tip
"The bigger the interface, the weaker the abstraction." 
Keep your interfaces small. Go's standard library has many interfaces with only one or two methods (like `io.Reader` and `io.Writer`). These are some of the most useful abstractions in the entire language.
