# PHASE 6 — Structs & Methods

Go is not an object-oriented language in the traditional sense. It has no classes or inheritance. Instead, it has `structs` and `methods`.

### Structs
A `struct` is a collection of fields. It is how you group related data.
```go
type User struct {
    ID    int
    Name  string
    Email string
}

u := User{ID: 1, Name: "Alice"}
```

### Methods
A method is just a function with a special "receiver" argument.
```go
func (u User) Greet() string {
    return "Hello, " + u.Name
}
```

### Pointer Receivers
If you want a method to modify the data in the struct, you must use a pointer receiver.
```go
func (u *User) UpdateEmail(newEmail string) {
    u.Email = newEmail
}
```

### Composition (Embedding)
Instead of inheriting from a "BaseUser," Go encourages "embedding" one struct into another.
```go
type Admin struct {
    User  // Embedding
    Level int
}

a := Admin{User: User{Name: "Bob"}, Level: 10}
fmt.Println(a.Name) // a has access to User fields
```

### Why does this exist?
Structs and methods exist to organize code. By attaching methods to structs, you group data with the operations that act on that data.

### Why is it done this way?
Go prefers "composition over inheritance." Inheritance hierarchies often become rigid and fragile. Composition is more flexible—you can build complex objects by combining smaller, simpler ones.

### Why does this matter in real systems?
In large systems, deep inheritance trees are a nightmare to refactor. If you change a base class, you might break 50 subclasses. In Go, because there is no inheritance, you can change one part of the system with much less risk of "spooky action at a distance."

### Value vs. Pointer Semantics
- Use **Value receivers** if the struct is small and doesn't need to be modified.
- Use **Pointer receivers** if the struct is large (to avoid copying it in memory) or if you need to change its fields.
Consistency is key. If a struct has one pointer receiver method, all its methods should likely be pointer receivers.
