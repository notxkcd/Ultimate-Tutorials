# PHASE 10 — Concurrency

Concurrency is Go's "killer feature." It was designed from the ground up to make high-performance, multi-core programming easy.

### Goroutines
A goroutine is a lightweight thread managed by the Go runtime. You start one by adding the `go` keyword before a function call.
```go
go doWork() // Runs in the background
```
You can start thousands (even millions) of goroutines because they only use a few kilobytes of memory.

### Channels
Channels are the "pipes" used to communicate between goroutines.
```go
ch := make(chan string)

go func() {
    ch <- "Done!" // Send a value
}()

msg := <-ch // Receive a value (blocks until one is sent)
```

### Buffered vs. Unbuffered
- **Unbuffered:** Sending blocks until someone is ready to receive.
- **Buffered:** `make(chan int, 10)`. Sending only blocks when the buffer is full.

### `select`
The `select` statement lets a goroutine wait on multiple channel operations.
```go
select {
case msg := <-ch1:
    fmt.Println(msg)
case ch2 <- "Hello":
    fmt.Println("Sent")
case <-time.After(time.Second):
    fmt.Println("Timeout")
}
```

### Why does this exist?
Concurrency exists to make better use of modern multi-core hardware. Instead of one task waiting for another, they can run in parallel.

### Why is it done this way?
Go follows the mantra: "Do not communicate by sharing memory; instead, share memory by communicating." By using channels instead of shared variables with locks (mutexes), you avoid a whole class of bugs like deadlocks and race conditions.

### Why does this matter in real systems?
Scalability. A web server in Go can handle thousands of concurrent requests by spawning a goroutine for each one. Because goroutines are so cheap, Go handles this with much less overhead than traditional "thread-per-request" languages.

### Mutexes (`sync.Mutex`)
Sometimes you *do* need to share memory. Use a `Mutex` to "lock" a piece of data so only one goroutine can touch it at a time.
```go
var mu sync.Mutex
mu.Lock()
count++
mu.Unlock()
```

### The `context` package
Context is used to signal cancellation or timeouts to a tree of goroutines. It is essential for production Go code.
```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
// Pass ctx to functions that do I/O or long tasks
```
