# Writing Maintainable Elixir

Mastery isn't about writing "clever" code. It is about writing **Maintainable** code—code that your future self (or a teammate) can understand in six months.

## 1. Documentation is Code
As we saw with Doctests (Phase 7), documentation is vital.
- `@moduledoc`: Explains what a module *is* for.
- `@doc`: Explains what a function *does*.

## 2. Typespecs
Elixir is dynamic, but we can add "Typespecs" to our functions. This tells the developer (and tools like **Dialyzer**) what kind of data is expected.

```elixir
@spec add(integer(), integer()) :: integer()
def add(a, b), do: a + b
```

## 3. The "Library vs. Application" Split
A professional Elixir project is often an "Umbrella" or a series of decoupled modules. 
- **The Core:** Plain Elixir modules (no Phoenix, no Database). This is your business logic.
- **The Interface:** Phoenix, CLI, or Cron jobs that *use* the Core.

## Why does this exist?

Maintainability exists because **Code is read more often than it is written**. 

By using Typespecs and clear documentation, you are reducing the "Cognitive Load" for the next person. They don't have to guess what `user` is; they can see the spec and know it's a `%User{}` struct.

## Why is it done this way? (The "Naming" Rule)

In Elixir, we prefer **Explicit over Implicit**. 
- We don't use "magic" global variables.
- We don't use "auto-loading" of files.
- We prefer passing arguments over "injecting" dependencies.

**Why?** Because when you look at an Elixir function, everything it needs is right there in the arguments. There are no "hidden surprises."

## Why does this matter in real systems?

Large systems live for many years. Developers come and go. 
An Elixir system that follows these patterns—clean separation, clear specs, and thorough documentation—is a joy to work in. It allows a new developer to become productive in days instead of weeks, because the code is self-explanatory and predictable.

---

### Reflection
Look at a function you wrote earlier. Add a `@doc` and a `@spec` to it. Notice how it forces you to think clearly about exactly what inputs you are allowing and what the output will be. This "clarity of thought" is the mark of a master.
