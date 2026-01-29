# Testing with ExUnit

In the Elixir community, testing is not an "afterthought." It is a core part of the culture. Elixir comes with a built-in testing framework called **ExUnit**.

## What is ExUnit?
ExUnit is a powerful, yet simple, testing tool. Because Elixir functions are mostly pure (see Phase 4), testing them is very straightforward.

```elixir
defmodule MathTest do
  use ExUnit.Case

  test "adds two numbers" do
    assert Math.add(1, 1) == 2
  end
end
```

## Doctests (Documentation that Tests)
One of Elixir's coolest features is the **Doctest**. 
You can write examples in your documentation, and ExUnit will actually run those examples as part of your test suite!

```elixir
defmodule Math do
  @doc """
  Adds two numbers.

  ## Examples

      iex> Math.add(1, 2)
      3

  """
  def add(a, b), do: a + b
end
```

## Why does this exist?

Testing exists to give you **Confidence**. 

Because Elixir systems are concurrent and often distributed, you need to be sure that your individual components work exactly as expected. ExUnit is designed to run tests in **parallel**, making your test suite incredibly fast.

## Why is it done this way? (The "No Magic" Assert)

In many languages, you have 50 different types of assertions (`assert_equals`, `assert_contains`, etc.). 
In ExUnit, you mostly just use `assert`. 
**Why?** Because Elixir is great at pattern matching and macros. When `assert 1 == 2` fails, ExUnit is smart enough to look at the code and tell you exactly what was on the left and what was on the right. You don't need a special function for every type of comparison.

## Why does this matter in real systems?

Fast tests mean that developers actually run them. 
If your test suite takes 10 minutes to run, you'll only run it before you deploy. If it takes 10 seconds, you'll run it every time you change a line of code. ExUnit's speed encourages a workflow of constant validation, leading to much higher code quality.

---

### Reflection
Think about "Doctests." By making documentation runnable, Elixir solves the problem of "Outdated Docs." If you change your code but forget to update the documentation, the tests will fail. This ensures that your documentation is always accurate for future developers.
