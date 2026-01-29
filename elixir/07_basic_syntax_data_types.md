# Basic Syntax & Data Types

Elixir's data types are the building blocks of your system. Because Elixir is functional, these types are **simple**. They don't have "methods" attached to them like objects in Java or Python. Instead, you pass these types *into* functions.

## 1. Numbers (Integers and Floats)
Elixir supports integers of any size. It also supports floats with 64-bit precision.
```elixir
10          # Integer
0x1F        # Hexadecimal (31)
3.14        # Float
1.0e-10     # Scientific notation
```

## 2. Atoms (The "Names")
An atom is a constant whose name is its own value. They start with a colon `:`.
```elixir
:ok
:error
:apple
```
If you know Ruby, these are like Symbols. If you know C, they are like Enums.
**Why do they exist?** Atoms are used to represent the *state* of something. Instead of using strings like "success" or "failed," we use `:ok` or `:error`. They are very efficient because the VM only stores the name once.

## 3. Booleans and Nil
In Elixir, `true`, `false`, and `nil` are actually just **atoms** in disguise.
- `true` is the same as `:true`
- `false` is the same as `:false`
- `nil` is the same as `:nil` (represents the absence of a value)

## 4. Strings
Strings in Elixir are always UTF-8 encoded and are written between double quotes.
```elixir
"Hello world"
"Hello #{:world}" # String interpolation
```
Under the hood, strings are **Binaries** (sequences of bytes).

## Why does this exist? (The String/Atom distinction)

You might wonder: *Why not just use strings for everything?*
- **Atoms** are for "labels" that developers use (like `:ok`). They are compared by their memory address, which is nearly instant.
- **Strings** are for "data" that users provide (like "John Doe"). They are compared byte-by-byte, which is slower.

## Why is it done this way?

You'll notice Elixir has a very consistent syntax. Everything is either a piece of data (like an integer or atom) or a function call. There are very few "special cases" in the language. This makes the language easy to learn and its behavior very predictable.

## Why does this matter in real systems?

Because Elixir strings are UTF-8 by default, you never have to worry about "encoding issues" that plague older languages. Whether your user's name is in English, Chinese, or Arabic, Elixir handles it natively.

---

### Reflection
Open IEx and type `is_atom(true)`. Then type `is_atom(:true)`. Both will return `true`. This shows how Elixir simplifies things—even "Booleans" aren't a special magical type; they are just labels the VM understands.
