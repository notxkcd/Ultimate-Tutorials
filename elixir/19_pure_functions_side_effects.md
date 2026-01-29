# Pure Functions & Side Effects

Now that you know the syntax, we need to talk about **Design**. How do we decide where to put our code?

## Pure Functions
A "Pure Function" is a function that:
1. Always returns the same output for the same input.
2. Has no "Side Effects" (it doesn't touch the outside world).

```elixir
# Pure
def add(a, b), do: a + b

# Impure (Side Effect)
def add_and_log(a, b) do
  IO.puts("Adding #{a} and #{b}") # Side effect!
  a + b
end
```

## What are Side Effects?
A side effect is anything that "changes the world" or relies on a world that changes. 
- Printing to the terminal.
- Writing to a database.
- Getting the current time.
- Generating a random number.
- Reading a file.

## Why does this exist? (The "Box of Rocks" Analogy)

Imagine you have a box of rocks. 
- A **Pure Function** is like a scale. It tells you the weight of the rocks. No matter how many times you weigh them, the answer is the same. The rocks don't change.
- An **Impure Function** is like a person who might take a rock out, paint it red, or add a new rock while they are weighing them.

Pure functions are **predictable**. Predictable code is easy to test and easy to understand.

## Why is it done this way? (The 80/20 Rule)

In Elixir, we try to follow the **Functional Core, Imperative Shell** pattern.
- 80% of your code should be pure functions (The Core). This is your business logic: "How do we calculate a discount?", "How do we format a user's name?"
- 20% of your code handles the side effects (The Shell). This is where you talk to the database, the internet, or the user.

**Why?** Because the 80% (Pure) will almost never have bugs. If there is a bug, it will almost always be in the 20% (Impure). By separating them, you know exactly where to look when something goes wrong.

## Why does this matter in real systems?

Testing pure functions is a joy. You don't need to "mock" a database or "setup" a complex state. You just pass in data and check the result. 

By keeping our "side effects" separated, we make our systems much more resilient. If the database is down, only the "Impure Shell" fails. The "Functional Core" of our application—the logic that makes our business work—remains perfectly intact.

---

### Reflection
Think about a function that returns the "current price of Bitcoin." Is it pure or impure? 
It's impure! The price changes every second. To make it easier to test, you might split it: One function to *fetch* the raw data (Impure) and one function to *calculate* the price in different currencies (Pure).
