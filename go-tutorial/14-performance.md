# PHASE 14 — Performance Thinking

Go is fast, but it is not magic. Writing high-performance Go requires an intuition for how the language interacts with hardware.

### Allocation Awareness
Every time you use `make`, `new`, or take the address of a local variable, you might be "allocating" memory on the heap. Heap allocations are expensive because they must be cleaned up by the Garbage Collector (GC).

### Reducing Allocations
- **Pre-allocate slices:** If you know how big a slice will be, use `make([]int, 0, 100)`.
- **Reuse objects:** Use `sync.Pool` to reuse frequently allocated objects.
- **Avoid pointers for small structs:** Keeping data as a value on the stack is almost always faster.

### Profiling with `pprof`
Go has built-in profiling. You can see exactly which functions are using the most CPU or allocating the most memory.
```go
import _ "net/http/pprof"
// Start a web server and go to /debug/pprof
```

### Benchmarks
We saw benchmarks in Phase 12. Use them to prove that a "performance fix" actually makes the code faster.
```bash
go test -bench . -benchmem
```

### Why does this exist?
Performance thinking exists because Go is often used for high-throughput systems (like databases and proxies) where every microsecond matters.

### Why is it done this way?
Go’s GC is optimized for **low latency**, not maximum throughput. This means it tries to keep pauses short so your app stays responsive, but it might use more CPU to do so. Your job is to make the GC's life easier by allocating less.

### Why does this matter in real systems?
Cost and reliability. A more efficient app requires fewer servers (saving money) and is less likely to experience "tail latency" spikes (where a few requests are very slow) caused by GC pauses.

### When to Optimize
"Premature optimization is the root of all evil." 
1. Write clear, correct code first.
2. Measure with `pprof`.
3. Optimize only the parts that are actually slow.
