# Handling User Events

Now that we have a light, we need a switch. In LiveView, we use "Bindings" in our HTML to send events back to the server.

File: `lib/lumina_web/live/light_live.ex`

```elixir
defmodule LuminaWeb.LightLive do
  use LuminaWeb, :live_view

  def mount(_params, _session, socket) do
    {:ok, assign(socket, :brightness, 10)}
  end

  # 1. Update the Render with buttons
  def render(assigns) do
    ~H"""
    <div class="p-10">
      <h1 class="text-2xl">Front Porch Light</h1>
      <div class="bg-yellow-200 h-10 w-full mb-4" style={"width: #{@brightness}%"}></div>
      
      <button phx-click="off" class="bg-gray-200 p-2">Off</button>
      <button phx-click="down" class="bg-gray-200 p-2">Down</button>
      <button phx-click="up" class="bg-gray-200 p-2">Up</button>
      <button phx-click="on" class="bg-gray-200 p-2">On</button>
    </div>
    """
  end

  # 2. Handle the Events
  def handle_event("on", _params, socket) do
    {:noreply, assign(socket, :brightness, 100)}
  end

  def handle_event("off", _params, socket) do
    {:noreply, assign(socket, :brightness, 0)}
  end

  def handle_event("up", _params, socket) do
    # We ensure brightness doesn't go over 100
    new_brightness = min(socket.assigns.brightness + 10, 100)
    {:noreply, assign(socket, :brightness, new_brightness)}
  end

  def handle_event("down", _params, socket) do
    # We ensure brightness doesn't go below 0
    new_brightness = max(socket.assigns.brightness - 10, 0)
    {:noreply, assign(socket, :brightness, new_brightness)}
  end
end
```

## How Events Flow
1.  **Browser:** User clicks the "Up" button.
2.  **LiveView.js:** Sees `phx-click="up"`. Sends a message `["up", {}]` over the WebSocket.
3.  **Server:** The LiveView process receives the message and calls `handle_event("up", ...)`.
4.  **Server:** `handle_event` updates the `brightness` in the socket.
5.  **Server:** LiveView automatically re-renders and sends the tiny change back to the browser.

## Why does this exist?
Events exist to provide **Interactivity**. 
In a traditional web app, you would have to submit a form or use AJAX to send data to the server and then reload the page. LiveView makes it feel like a local desktop application.

## Why is it done this way? (Pattern Matching)
Notice we have four versions of `handle_event`. 
**Why?** Elixir's pattern matching allows us to keep our code clean. Instead of one giant "if/else" block, we have small, focused functions for each action.

## Why does this matter in real systems?
In real systems, **State Consistency** is the goal. 
Because the math (like `min(...)` and `max(...)`) happens on the server, you are 100% certain that the `brightness` value is always correct. You don't have to trust the browser to do the math correctly.

---

### Reflection
What happens if you click a button twice very quickly? 
LiveView handles "Debouncing" and "Throttling" for you. It ensures that the server isn't overwhelmed by too many events, keeping your app fast and responsive.
