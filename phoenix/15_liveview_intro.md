# Thinking in State: LiveView

LiveView allows you to build rich, real-time interactive UIs without writing any JavaScript. To understand it, you must stop thinking in "Pages" and start thinking in **State**.

## The Mental Model: "The Mirror"
Imagine your UI is a mirror of a piece of data on the server.
1. The user clicks a button.
2. The browser sends a tiny message over a WebSocket.
3. The server changes the data (the **State**).
4. The mirror (the UI) automatically updates to reflect the new data.

## A Simple LiveView
File: `lib/amethyst_web/live/counter_live.ex`

```elixir
defmodule AmethystWeb.CounterLive do
  use AmethystWeb, :live_view

  # 1. Initialize the state
  def mount(_params, _session, socket) do
    {:ok, assign(socket, :count, 0)}
  end

  # 2. Handle an event
  def handle_event("increment", _params, socket) do
    new_count = socket.assigns.count + 1
    {:noreply, assign(socket, :count, new_count)}
  end

  # 3. Render the UI
  def render(assigns) do
    ~H"""
    <div>
      <p>Count: <%= @count %></p>
      <button phx-click="increment">Add +1</button>
    </div>
    """
  end
end
```

## Why does this exist?
LiveView exists to eliminate the **"Double-Effort"** of modern web dev. 
Usually, you have to write validation logic in the Backend (Elixir) and also in the Frontend (JavaScript). With LiveView, you write it once in Elixir, and it "just works" everywhere.

## Why is it done this way? (Optimized Diffs)
When the state changes, LiveView doesn't send the whole page back. It only sends the **Change**.
**Why?** Because it's much faster. Over a WebSocket, sending "the number 4 changed to 5" is much lighter than reloading a whole page. This makes LiveView feel as fast as a React app, but with 1/10th of the code.

## Why does this matter in real systems?
In real systems, "State" is the hardest thing to manage. 
In a React app, you have to worry about the state in the browser getting out of sync with the database. In LiveView, the **Source of Truth** is always the server. This eliminates entire categories of "Sync Bugs" and makes your application much more reliable.

---

### Reflection
Notice `mount/3`. This is where the life of a LiveView begins. It is called twice: once for the initial HTML page load, and again when the WebSocket connects. This ensures your app is SEO-friendly and fast-loading.
