# Managing State Without Mutation

In Object-Oriented Programming (OOP), an object "holds" state. You have a `User` object, and you call `user.save()` or `user.update_age(30)`. The object itself changes.

In Elixir, we have **No Mutation**. So how do we keep track of a user's age, a shopping cart, or a game score?

## The Solution: State as an Argument

The secret is that "State" is just a piece of data that we pass from one function call to the next.

Imagine a simple Counter:
```elixir
defmodule Counter do
  def start, do: 0
  
  def increment(current_state) do
    current_state + 1
  end
end

# Usage:
state = Counter.start()        # state is 0
state = Counter.increment(state) # state is now 1
state = Counter.increment(state) # state is now 2
```

We aren't "changing" the counter. We are taking the *old* state and calculating the *new* state.

## Why does this exist?

This design exists to make **Concurrency** safe. 

If "State" were a physical thing that lived in one place, two processes trying to change it at the same time would cause a conflict. 
By making state just a piece of data being passed around, every process can have its own independent "history" of that state.

## Why is it done this way? (The "Game Loop" Intuition)

Think of a video game. Every 60th of a second, the game "ticks." 
1. It takes the current position of the player.
2. It calculates the new position based on the buttons being pressed.
3. It draws the new frame.

The "State" of the game is just the data passed from Frame 1 to Frame 2. Elixir applies this same logic to everything: web requests, database connections, and background jobs.

## Why does this matter in real systems?

This is how Elixir achieves **Fault Tolerance**. 
Because state is just data passed into a function, if a process crashes, we don't have a "corrupted object" left in memory. We just have the last known good piece of data. We can start a new process, pass that data back in, and keep going as if nothing happened.

In Phase 6, we will see how `GenServer` automates this "pass the state" pattern for us, but underneath, it is still just a function calling itself with new data.

---

### Reflection
If you wanted to keep track of a list of "Undo" actions in a text editor, how would you do it using this pattern?
(Hint: Your "State" could be a list of strings. Every time the user types, you prepend the new string to the list. To "Undo," you just take the `tail` of that list!)
