# PHASE 8 — Errors & Robustness

In Go, errors are not exceptions. They are values. This is a fundamental design choice that leads to clear, predictable code.

### The `error` type
Go has a built-in `error` interface:
```go
type error interface {
    Error() string
}
```
If a function can fail, it should return an `error` as its last return value.

### Creating Errors
- `errors.New("something went wrong")`: For simple text errors.
- `fmt.Errorf("user %d not found", id)`: For formatted errors with variables.

### Handling Errors
The "Guard Clause" is the idiomatic way to handle errors in Go:
```go
val, err := doSomething()
if err != nil {
    // Handle the error and return early
    return fmt.Errorf("could not do something: %w", err)
}
// Happy path continues here
```

### Wrapping and Unwrapping
Use the `%w` verb in `fmt.Errorf` to "wrap" an error. This preserves the original error so you can check it later.
```go
if errors.Is(err, os.ErrNotExist) {
    // The error (or one of its wrapped errors) is a "not found" error
}
```

### Why does this exist?
Errors exist as values to make the "sad path" as visible as the "happy path." In languages with exceptions, it's easy to forget that a line of code could fail. In Go, you are forced to deal with it.

### Why is it done this way?
Explicit error handling prevents hidden control flow. You can read a Go function from top to bottom and see exactly where it might fail and how it handles that failure. No "magic" jumps to a `catch` block 50 lines away.

### Why does this matter in real systems?
Reliability. Most system failures are caused by unhandled edge cases. Go’s verbosity in error handling is a feature, not a bug—it ensures that you, the engineer, have considered what happens when things go wrong.

### Sentinel Errors vs. Typed Errors
- **Sentinel Errors:** Pre-defined variables like `io.EOF` or `sql.ErrNoRows`. Use `errors.Is` to check for them.
- **Typed Errors:** Custom structs that implement the `error` interface. Use `errors.As` to check for them and access their fields.
```go
var myErr *MyCustomError
if errors.As(err, &myErr) {
    fmt.Println(myErr.Code)
}
```
