# Stateless vs. Stateful Components

As your LiveView gets larger, you will want to break it into pieces. You have two choices: **Functional Components** and **LiveComponents**.

## 1. Functional Components (Stateless)
These are just pure functions that return HTML. They are for **Presentation**.
```elixir
def my_button(assigns) do
  ~H"""
  <button class="bg-blue-500 text-white p-2 rounded">
    <%= render_slot(@inner_block) %>
  </button>
  """
end
```
**Use when:** You want to reuse a piece of UI (like a button or a header) but it doesn't need to handle its own events.

## 2. LiveComponents (Stateful)
These are separate modules that have their own `mount`, `update`, and `handle_event`. 
```elixir
defmodule LuminaWeb.LightSliderComponent do
  use LuminaWeb, :live_component

  def render(assigns) do
    ~H"""
    <div id={@id}>
      <input type="range" phx-target={@myself} phx-change="update" />
    </div>
    """
  end

  def handle_event("update", %{"value" => v}, socket) do
    # Logic just for this component...
  end
end
```
**Use when:** You have a complex piece of UI (like a data table or a chat widget) that should manage its own logic and events.

## Why does this exist?
Components exist to **Encapsulate Complexity**. 
Instead of one giant file with 1,000 lines of code, you have a small "Orchestrator" (the LiveView) and several specialized "Workers" (the Components).

## Why is it done this way? (Targeted Updates)
LiveComponents allow for **Optimized Diffs**. 
If a change only affects one specific component, LiveView only re-renders that component. It doesn't even have to look at the rest of the page.

## Why does this matter in real systems?
In real systems, **Performance at Scale** is the challenge. 
Using stateful components with `phx-target={@myself}` ensures that events are handled directly by the component, reducing the work the main LiveView process has to do. This makes your UI feel snappy even as the page gets more and more complex.

---

### Reflection
A common mistake is making *everything* a stateful component. 
**Rule of thumb:** Start with a functional component. Only upgrade to a stateful `LiveComponent` if you need to handle events (`handle_event`) within that specific piece of the UI.
