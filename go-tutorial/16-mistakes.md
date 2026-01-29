# PHASE 16 — Common Mistakes & Pitfalls

Even experienced Gophers make these mistakes. Learning to spot them will save you hours of debugging.

### 1. Ignoring Errors
```go
// BAD
val, _ := doSomething() 
```
Never ignore an error unless you are 100% sure it doesn't matter (and even then, add a comment explaining why).

### 2. Overusing Interfaces
Don't create an interface until you have at least two implementations. Premature abstraction makes code harder to follow. "Accept interfaces, return structs."

### 3. Goroutine Leaks
A goroutine that waits forever on a channel that will never be sent to is a "leak." Over time, these consume memory and can crash your app.
```go
// BAD: This goroutine will hang forever if work is never sent
go func() {
    for msg := range ch {
        fmt.Println(msg)
    }
}()
```
Always have a plan for how a goroutine will exit (usually via a `context` or a "quit" channel).

### 4. Premature Optimization
Don't use `unsafe` or complex `sync.Pool` logic until you have measured and proven that you need it.

### 5. Shadowing Variables
```go
x := 1
if true {
    x := 2 // This is a NEW x, it shadows the outer one
    fmt.Println(x) // 2
}
fmt.Println(x) // 1
```

### Why does this exist?
Mistakes happen because Go's simplicity can be deceptive. Because it's easy to write, it's easy to forget the underlying complexities of memory and concurrency.

### Why does this matter in real systems?
A goroutine leak in a service that runs for months will eventually take down the server. An ignored error in a financial transaction can cost thousands of dollars.

### The "Senior" Check
A senior Go engineer's code looks "boring." If you find yourself doing something very clever with channels or interfaces, take a step back and ask: "Is there a simpler way?"
