# Enums: Working with Collections

If recursion is the "how" of processing data in Elixir, the `Enum` module is the "what." 

The `Enum` module contains over 100 functions for working with "enumerables" (lists, maps, ranges, etc.). It is the most used module in the entire language.

## Common Enum Functions
You don't need to memorize them, but you should know these exist:
- `Enum.map`: Transform every item.
- `Enum.filter`: Keep items that match a rule.
- `Enum.reduce`: Turn a collection into a single value (like a sum).
- `Enum.find`: Find the first item that matches.
- `Enum.sort`: Order the items.

```elixir
numbers = [1, 2, 3, 4, 5]

# Get the squares of even numbers
even_squares = 
  numbers
  |> Enum.filter(fn n -> Integer.is_even(n) end)
  |> Enum.map(fn n -> n * n end)
```

## Why does this exist?

We could do all of this using recursion. But `Enum` provides a standardized, high-level way to express common operations. It makes your code more readable by saying "I am mapping over this list" rather than forcing the reader to decode a recursive function.

## Why is it done this way? (Eager vs. Lazy)
The `Enum` module is **Eager**. This means if you have a list of 1,000,000 items and you call `Enum.map`, it will create a *new* list of 1,000,000 items immediately.

Elixir also has a `Stream` module which is **Lazy**. It only does the work when you finally "need" the result.
**Why?** Because sometimes you are working with an infinite list (like "every prime number") or a very large file. `Stream` lets you process those without running out of memory.

## Why does this matter in real systems?

Almost every task in a web server involves a collection: a list of users, a list of messages, a list of product prices. Mastering `Enum` is how you become a productive Elixir developer. It allows you to write complex data pipelines that are clear, concise, and easy to maintain.

---

### Reflection
Try to imagine how `Enum.map([1, 2, 3], fn n -> n * 2 end)` works under the hood. 
It's just a recursive function that takes the head, applies the function, and prepends it to the result of mapping over the tail!
```elixir
def map([], _func), do: []
def map([head | tail], func), do: [func.(head) | map(tail, func)]
```
The `Enum` module is just a collection of these patterns made convenient for you.
