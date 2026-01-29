# Recursion: Mental Models

Here is a shock for many newcomers: **Elixir does not have `for` or `while` loops.**

If you want to do something multiple times, or walk through a list, you use **Recursion**. A recursive function is a function that calls itself.

## The Mental Model: "The Mirror"
Imagine you are standing between two mirrors. You see an infinite series of "yous."
In programming, recursion is about breaking a big problem down into a smaller version of the same problem, until you reach a version so small it's easy to solve.

## The "List" Example
Imagine you want to sum a list of numbers: `[1, 2, 3]`.
1. The sum of `[1, 2, 3]` is `1` plus the sum of `[2, 3]`.
2. The sum of `[2, 3]` is `2` plus the sum of `[3]`.
3. The sum of `[3]` is `3` plus the sum of `[]` (empty list).
4. The sum of `[]` is `0`.

```elixir
defmodule Math do
  def sum([]), do: 0 # The Base Case
  def sum([head | tail]) do
    head + sum(tail) # The Recursive Step
  end
end
```

## Why does this exist?

Recursion exists because of **Immutability**. 
In a `for` loop, you usually have a counter like `i = i + 1`. But in Elixir, you can't change `i`! Since we can't mutate a counter, we instead pass the *new* value of the counter into a new call of the function.

## Why is it done this way?

You might think recursion is "harder" than looping. But once you learn the pattern, it's actually much more powerful. 

Every recursive function has two parts:
1. **The Base Case:** When to stop (e.g., "The list is empty").
2. **The Recursive Step:** Do a tiny bit of work and call yourself with the rest of the problem.

This matches the "Assembly Line" thinking of functional programming.

## Why does this matter in real systems?

Recursion is the natural way to handle hierarchical data (like a folder structure or a JSON tree). Because Elixir is built on recursion, it handles these complex structures much more elegantly and with less code than imperative languages.

---

### Reflection
Try to imagine how you would count the number of items in a list using recursion. 
1. If the list is empty, the count is 0.
2. If the list has items, the count is 1 + (the count of the *rest* of the list).
This pattern of "Head and Tail" (`[head | tail]`) is the most common pattern in Elixir development.
