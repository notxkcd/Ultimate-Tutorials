# GenServer: The Generic Server

The `GenServer` is the most important "behavior" in Elixir. It is a process that can store state, run code in the background, and talk to other processes.

## The Mental Model: "The Dedicated Assistant"
Imagine you have an assistant. 
1. You give them a notebook (the **State**).
2. You tell them: "If I ask for the current count, tell me. If I tell you to add to the count, do it."
3. The assistant sits in their own office (the **Process**) and waits for your requests.

## The Two Types of Requests
- **Call (Synchronous):** You ask a question and **wait** for an answer. (Like a phone call).
- **Cast (Asynchronous):** You give an instruction and **don't wait**. (Like sending a postcard).

## A Simple GenServer
```elixir
defmodule Stack do
  use GenServer

  # 1. Starting the process
  def start_link(initial_stack) do
    GenServer.start_link(__MODULE__, initial_stack)
  end

  # 2. Call: Wait for a reply
  def handle_call(:pop, _from, [head | tail]) do
    {:reply, head, tail} # Send 'head' back, keep 'tail' as new state
  end

  # 3. Cast: Don't wait
  def handle_cast({:push, element}, current_stack) do
    {:noreply, [element | current_stack]} # Just update the state
  end
end
```

## Why does this exist?

GenServer exists to give us a **consistent interface** for stateful processes. 

Because every GenServer follows the same structure, any Elixir developer can look at your `Stack` module and immediately understand how it works. It also handles edge cases (like what to do if the process is shutting down) that you would otherwise have to write yourself.

## Why is it done this way? (The "Client" vs "Server" Distinction)

In a GenServer file, you usually have two types of functions:
1. **Client API:** Functions that other parts of your app call (e.g., `Stack.pop(pid)`).
2. **Server Callbacks:** Functions that run *inside* the GenServer process (e.g., `handle_call`).

This separation is brilliant because it hides the "concurrency" from the rest of your app. Your other modules just call a regular function; they don't even have to know they are talking to a background process.

## Why does this matter in real systems?

A typical Elixir app has hundreds of GenServers. 
- One for each active user.
- One for each database connection pool.
- One for a background cache.
- One for a rate-limiter.

By using GenServers, you turn your application into a city of independent workers, each doing one thing well and communicating through a clear, standardized language.

---

### Reflection
Look at the `handle_call` return: `{:reply, head, tail}`. 
Notice how we are still following the functional rule! We receive the old state (`[head | tail]`) and we return the new state (`tail`). The GenServer behavior handles the "loop" that passes that state from one call to the next.
