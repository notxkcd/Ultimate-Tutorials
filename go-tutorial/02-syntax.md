# PHASE 2 — Basic Syntax & Types

Go's syntax is clean and concise. It borrows the "curly brace" style from C but removes much of the clutter.

### Packages
Every Go file starts with a `package` declaration. 
- Files in the same folder must belong to the same package.
- The `main` package is special; it tells Go that this file contains the entry point of the program.

### The `main` function
The `func main()` is where your program starts. It takes no arguments and returns nothing.

### Variables
There are two main ways to declare variables:

1. **The `var` keyword:** Useful for package-level variables or when you want to be explicit.
   ```go
   var name string = "Gopher"
   ```
2. **Short declaration (`:=`):** Used inside functions. Go infers the type for you.
   ```go
   age := 10 // age is inferred as an int
   ```

### Constants
Constants are declared with the `const` keyword and must be known at compile-time.
```go
const Pi = 3.14159
```

### Primitive Types
- `int`, `int8`, `int32`, `int64`: Integers of various sizes.
- `float32`, `float64`: Floating point numbers.
- `string`: A sequence of bytes (usually UTF-8 text).
- `bool`: `true` or `false`.

### Zero Values
In Go, variables are never "uninitialized." If you don't give them a value, they get their "zero value":
- `int`: `0`
- `float`: `0.0`
- `bool`: `false`
- `string`: `""` (empty string)
- `pointers/interfaces/slices`: `nil`

### Why does this exist?
Zero values exist to eliminate a huge category of bugs where a program crashes because it tried to read an uninitialized memory location. In Go, a variable is always safe to read immediately.

### Why is it done this way?
Go uses type inference (`:=`) to keep the code readable. However, it remains "statically typed," meaning once `age` is an `int`, it can never become a `string`. This gives you the speed of writing code like Python but the safety of a language like C++.

### Why does this matter in real systems?
Static typing catches errors before the code even runs. If you try to add a string to an integer, Go will refuse to compile. This is much better than finding out the program crashed while a customer was using it.

### Type Conversion
Go is very strict. You cannot add an `int32` to an `int64` without an explicit conversion.
```go
var x int32 = 10
var y int64 = 20
// sum := x + y // Error!
sum := int64(x) + y // Correct
```
This forces you to be intentional about how data is handled.
