# PHASE 12 — Testing & Tooling

Go makes testing a first-class citizen. You don't need a third-party library to write unit tests, benchmarks, or fuzz tests.

### `testing` package
Test files must end in `_test.go` and live in the same package as the code they test.
```go
func TestAdd(t *testing.T) {
    result := Add(2, 2)
    if result != 4 {
        t.Errorf("Expected 4, got %d", result)
    }
}
```

### Table-Driven Tests
This is the idiomatic way to write tests in Go. It makes it easy to test many inputs with a single test function.
```go
func TestMultiply(t *testing.T) {
    tests := []struct {
        a, b, expected int
    }{
        {2, 3, 6},
        {0, 5, 0},
        {-1, 4, -4},
    }
    for _, tt := range tests {
        result := Multiply(tt.a, tt.b)
        if result != tt.expected {
            t.Errorf("Multiply(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
        }
    }
}
```

### `go test`
Run all tests in the current directory:
```bash
go test -v
```
Check code coverage:
```bash
go test -cover
```

### Benchmarks
Benchmarks are used to measure the performance of your code.
```go
func BenchmarkFib(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Fib(20)
    }
}
```

### Tooling
- `go fmt`: Formats your code. Always run this before committing.
- `go vet`: Scans your code for common mistakes (like unreachable code or mismatched printf arguments).
- `go mod tidy`: Cleans up your `go.mod` file by removing unused dependencies.

### Why does this exist?
Testing and tooling are built-in to ensure that every Go project has a high bar for quality.

### Why is it done this way?
By having one way to test and one way to format code, Go eliminates "bikeshedding" (pointless arguments over style). Every Go developer can read and run the tests of every other Go project.

### Why does this matter in real systems?
Reliability at scale. When you have hundreds of services, having a unified way to run tests and check quality is essential for a healthy CI/CD pipeline.

### Fuzz Testing
Go also has built-in support for fuzzing—where the tool generates random inputs to find edge cases that cause crashes.
```go
func FuzzReverse(f *testing.F) {
    f.Add("hello")
    f.Fuzz(func(t *testing.T, s string) {
        Reverse(s) // Should not panic
    })
}
```
