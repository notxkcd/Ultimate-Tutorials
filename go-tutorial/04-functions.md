# PHASE 4 — Functions

In Go, functions are the building blocks of logic. They are simple, explicit, and have a few unique characteristics that encourage robust code.

### Declaration
A function is declared with the `func` keyword.
```go
func add(a int, b int) int {
    return a + b
}
```

### Multiple Return Values
This is one of Go's most important features. A function can return more than one value.
```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("cannot divide by zero")
    }
    return a / b, nil
}
```

### Named Returns
You can name the return variables in the function signature. They are initialized to their zero values.
```go
func getCoords() (x, y int) {
    x = 10
    y = 20
    return // "Naked" return uses x and y
}
```
*Note: Use named returns sparingly, mainly for documentation. Naked returns can make long functions hard to read.*

### Why does this exist?
Multiple return values exist primarily to support Go's error handling. Instead of throwing an exception (which is "invisible"), Go functions return an error as the last value.

### Why is it done this way?
Go avoids exceptions because they often lead to "spaghetti" logic where the flow of control jumps around unpredictably. By returning an error, Go forces the caller to acknowledge the possibility of failure immediately.

### Why does this matter in real systems?
In production, most "crashes" happen because an error was ignored. Go’s "error-first" design makes it difficult to ignore failures. It leads to more verbose code, but much more reliable systems.

### Blank Identifier (`_`)
If a function returns values you don't need, you can discard them using the underscore.
```go
val, _ := divide(10, 2) // We don't care about the error here
```

### Variadic Functions
Functions that take an arbitrary number of arguments.
```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```
