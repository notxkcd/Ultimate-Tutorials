# PHASE 3 — Control Flow

Go's control flow is intentionally limited. There are no `while` or `do-while` loops. There is only `for`. This simplicity makes code easier to read.

### `if` statements
The parentheses around the condition are optional, but the curly braces are mandatory.
```go
if age >= 18 {
    fmt.Println("Adult")
} else {
    fmt.Println("Minor")
}
```
Go also allows an "initialization" statement inside the `if`:
```go
if val := calculate(); val > 10 {
    fmt.Println(val)
}
// val is not accessible here
```

### `for` loops
The `for` loop is the only looping construct in Go. It has three forms:

1. **The "C-style" loop:**
   ```go
   for i := 0; i < 5; i++ {
       fmt.Println(i)
   }
   ```
2. **The "While-style" loop:**
   ```go
   for age < 100 {
       age++
   }
   ```
3. **The "Infinite" loop:**
   ```go
   for {
       // do something forever
       break // unless we break
   }
   ```

### `switch`
Go's `switch` is cleaner than C or Java. It does not "fall through" by default, so you don't need `break` statements.
```go
switch day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
case "Monday":
    fmt.Println("Back to work")
default:
    fmt.Println("Weekday")
}
```

### `defer`
This is a unique and powerful Go feature. A `defer` statement delays the execution of a function until the surrounding function returns.
```go
func main() {
    defer fmt.Println("Goodbye")
    fmt.Println("Hello")
}
// Output:
// Hello
// Goodbye
```

### Why does this exist?
`defer` exists to ensure that cleanup (like closing a file or a network connection) happens no matter how the function exits (even if it panics).

### Why is it done this way?
Go has no `while` loop because `for` can do everything `while` can do. By having only one keyword for loops, Go reduces the cognitive load on the reader. There is only one way to loop.

### Why does this matter in real systems?
In real systems, resource leaks (forgetting to close a database connection) are a major cause of downtime. By putting a `defer file.Close()` immediately after opening a file, you guarantee the resource is freed.

### `break` and `continue`
These work as they do in other languages. `break` exits the loop, and `continue` skips to the next iteration.
