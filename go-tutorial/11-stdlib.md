# PHASE 11 — Standard Library Deep Dive

Go's standard library is often called "the place where frameworks go to die." It is incredibly powerful and includes everything you need to build a production-grade web server or CLI tool.

### `net/http`
Building a web server is simple:
```go
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprint(w, "Hello, Gopher!")
})
http.ListenAndServe(":8080", nil)
```

### `encoding/json`
Encoding and decoding JSON is a core task. Use struct tags to map JSON keys to Go fields.
```go
type User struct {
    Name string `json:"user_name"`
}
```

### `time`
Handling dates, times, and durations.
```go
now := time.Now()
later := now.Add(24 * time.Hour)
```

### `os` and `io`
- `os`: Interacting with the operating system (files, environment variables).
- `io`: Abstracting input and output (Readers and Writers).

### `sync`
Primitives for synchronization (WaitGroup, Mutex, Once).
```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    doWork()
}()
wg.Wait() // Waits for all work to be done
```

### Why does this exist?
The standard library exists to provide a stable, high-quality foundation for all Go developers.

### Why is it done this way?
Go's stdlib focuses on interfaces (like `io.Reader`). This means that many different parts of the library work together seamlessly. For example, you can "read" from a file, a network socket, or a string using the same `io.Reader` interface.

### Why does this matter in real systems?
Dependencies are a liability. Every third-party library you add is a potential security hole or a breaking change in the future. By using the standard library for 90% of your work, your project remains lightweight, secure, and easy to maintain for years.

### Exploration Tip
Don't be afraid to read the source code of the standard library. It is written in Go and is a masterclass in how to write idiomatic, high-performance Go code. You can find it in your GOROOT or on [pkg.go.dev](https://pkg.go.dev).
