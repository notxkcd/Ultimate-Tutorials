# Mastering Assigns

In Phase 1, we learned that the `socket` holds our state. But inside the socket is a specific Map called `assigns`.

## What is an Assign?
An "Assign" is any piece of data that your UI needs to display. 
In your `render` function, you access these as `@name`. 

```elixir
# On the server (Inside a handle_event or mount)
assign(socket, :name, "Alice")

# In the template
<h1>Hello, <%= @name %></h1>
```

## Immutable Updates
You never change the state of an existing socket.
```elixir
# WRONG (Imperative)
socket.assigns.brightness = 20

# RIGHT (Functional)
new_socket = assign(socket, :brightness, 20)
```
**Why?** Because Elixir is a functional language. Immutability allows the LiveView engine to compare the "Old Socket" and the "New Socket" to see exactly what changed.

## Why does this exist?
Assigns exist to be the **Bridge** between your logic and your UI. They are the only data that the template can see.

## Why is it done this way? (Efficiency)
LiveView uses a technique called **Change Tracking**. 
When you update an assign, LiveView marks that specific variable as "dirty." When it re-renders, it *only* checks the parts of the HTML that depend on that "dirty" variable. 
If you have 1,000 lines of HTML but only one line uses `@brightness`, LiveView won't even look at the other 999 lines.

## Why does this matter in real systems?
In real systems, **State Bloat** is a danger. 
A professional LiveView developer only puts data into `assigns` if it is **actually used in the UI**. If you have a large list of data that you only need for a calculation, keep it in a local variable, not in the `assigns`. This keeps the "diff" small and the app fast.

---

### Reflection
Open IEx and look at a socket struct. You will see `assigns` and also `changed`. The `changed` map is how LiveView knows exactly what to send over the wire. This is the "secret sauce" of LiveView's performance.
