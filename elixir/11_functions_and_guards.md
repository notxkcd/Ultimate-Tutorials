# Functions & Guards

In Elixir, functions are the primary tool for transformation. They come in two flavors: **Anonymous** and **Named**.

## 1. Anonymous Functions
These are functions without a name, often used for short-lived tasks.
```elixir
add = fn a, b -> a + b end
add.(1, 2) # Note the dot (.) between name and parentheses
```

## 2. Named Functions
These live inside modules. They are the backbone of your application.
```elixir
defmodule Math do
  def add(a, b) do
    a + b
  end
end

Math.add(1, 2) # No dot required
```

## The "Multiple Body" Power
In most languages, you write one function and use `if/else` inside it. In Elixir, you write **multiple versions** of the same function with different pattern matches.

```elixir
defmodule Greeter do
  def hello("Alice"), do: "Hello, Alice! Long time no see."
  def hello("Bob"),   do: "Hi Bob, how's the dog?"
  def hello(name),    do: "Hello, #{name}."
end
```
When you call `Greeter.hello("Alice")`, Elixir tries the first version. It matches, so it runs that one. If you call `Greeter.hello("Charlie")`, the first two fail, and it falls through to the third one.

## Guards (Refining the Match)
Sometimes pattern matching isn't enough. You might need to check if a number is even, or if a variable is a string. This is where **Guards** come in.

```elixir
defmodule Checker do
  def check(n) when n > 0, do: "Positive"
  def check(n) when n < 0, do: "Negative"
  def check(0),           do: "Zero"
end
```
The `when` keyword adds an extra condition that must be true for the match to succeed.

## Why does this exist?

Multiple function bodies and guards allow you to **separate your logic**. Instead of one giant function with 50 lines of `if/else`, you have 5 tiny functions that are each very easy to understand.

## Why is it done this way?

Elixir is designed to be **Declarative**. 
- **Imperative:** "Take this name. If it's Alice, do this. Else if it's Bob, do that..."
- **Declarative (Elixir):** "Here is what we do for Alice. Here is what we do for Bob. Here is what we do for everyone else."

This makes the code much more readable and easier to test.

## Why does this matter in real systems?

In a large system, requirements change. If you need to add a special greeting for "Dave," you just add one line: `def hello("Dave"), do: ...`. You don't have to touch or risk breaking the logic for Alice or Bob. This is called the "Open/Closed Principle," and Elixir makes it the default way of working.

---

### Reflection
What happens if you call `Greeter.hello(123)`? 
It will match the third version (`hello(name)`) and return `"Hello, 123"`. 
If you wanted to *ensure* it only worked for strings, how would you use a guard? (Hint: `when is_binary(name)`).
