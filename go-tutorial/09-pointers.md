# PHASE 9 — Pointers & Memory Model

Pointers often scare beginners, but in Go, they are simple and safe. There is no "pointer arithmetic" like in C.

### What is a Pointer?
A pointer is a variable that stores the **memory address** of another variable.
- `&`: The "address of" operator.
- `*`: The "dereference" operator (gives you the value at the address).

```go
x := 10
p := &x         // p is a pointer to an int (*int)
fmt.Println(*p) // 10
```

### Pointers in Functions
By default, Go passes everything **by value** (it makes a copy). If you want to modify a variable inside a function, you must pass a pointer.
```go
func increment(n *int) {
    *n++
}
```

### Stack vs. Heap
- **Stack:** Fast memory used for local variables. Automatically cleaned up when a function returns.
- **Heap:** Slower memory used for variables that need to live longer. Cleaned up by the Garbage Collector.

### Escape Analysis
Go's compiler is smart. It decides whether a variable should be on the stack or the heap. If a local variable is returned from a function, it "escapes" to the heap.
```go
func createUser() *User {
    u := User{Name: "Alice"}
    return &u // u escapes to the heap
}
```

### Why does this exist?
Pointers allow you to share data without copying it. If you have a 1MB struct, passing a 64-bit pointer is much faster than copying the whole 1MB.

### Why is it done this way?
Go doesn't have pointer arithmetic (like `p++`) because it is dangerous and makes the Garbage Collector's job much harder. By keeping pointers simple, Go stays safe while remaining fast.

### Why does this matter in real systems?
Garbage Collection (GC) pauses can slow down high-performance systems. By understanding "Escape Analysis," you can write code that keeps more variables on the stack, reducing the pressure on the GC and making your app smoother.

### Don't Panic About Pointers
In Go, you don't need to manually `free` memory. The GC takes care of it. Use pointers when you need to modify data or share large objects; otherwise, stick to values.
