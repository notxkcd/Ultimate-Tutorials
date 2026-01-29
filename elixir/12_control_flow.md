# Control Flow: Case, Cond, and If

While Elixir has an `if` statement, you will find that experienced Elixir developers rarely use it. Instead, we use constructs that leverage pattern matching.

## 1. Case (The Workhorse)
`case` is like a super-powered `switch` statement that uses pattern matching.
```elixir
case File.read("config.txt") do
  {:ok, contents} -> 
    "Read success: #{contents}"
  {:error, :enoent} -> 
    "File not found"
  {:error, reason} -> 
    "Failed because: #{reason}"
end
```
It looks at the result of the expression and finds the first pattern that matches.

## 2. Cond (The Multi-Condition)
When you need to check different conditions that aren't based on pattern matching (like comparing numbers), you use `cond`.
```elixir
cond do
  2 + 2 == 5 -> "Math is broken"
  true       -> "This is the default (else)"
end
```
`cond` stops at the first condition that evaluates to `true`.

## 3. If and Unless
Elixir has `if` and `unless`, but they are just macros.
```elixir
if 1 > 0 do
  "Success"
else
  "Failure"
end
```

## Why does this exist?

In most languages, `if` returns nothing or is a "statement." In Elixir, **everything is an expression**. This means `if`, `case`, and `cond` all **return a value**. 

```elixir
result = if true, do: "Yes", else: "No"
```

## Why is it done this way?

We prefer `case` over `if` because it forces us to think about **all possible outcomes**. 
If a function returns `{:ok, data}` or `{:error, reason}`, an `if` statement might accidentally ignore the error case. A `case` statement makes the error case visible and explicit.

## Why does this matter in real systems?

Using `case` with pattern matching leads to **Defensive Programming**. 
By matching against specific expected shapes, you ensure that your program doesn't continue with unexpected data. If a function returns something your `case` doesn't handle, Elixir will throw a `CaseClauseError` immediately. 

This prevents "silent failures" where a program keeps running but produces incorrect results. In Elixir, we would rather the system stop that specific task and restart it than let it calculate the wrong bank balance.

---

### Reflection
Look at the `cond` example again. Notice the `true ->` at the end. Because `cond` fails if no condition is met, we use `true` as a catch-all (like `else`). Why do you think Elixir doesn't have a special `else` keyword for `cond`? (Hint: It keeps the language simpler by reusing the concept of truthiness).
