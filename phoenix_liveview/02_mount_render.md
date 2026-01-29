# Mount, Render, and the Socket

The heart of a LiveView is a single Elixir module. Inside this module, two functions are mandatory: `mount/3` and `render/1`.

File: `lib/lumina_web/live/light_live.ex`

```elixir
defmodule LuminaWeb.LightLive do
  use LuminaWeb, :live_view

  # 1. The Birth (Mount)
  def mount(_params, _session, socket) do
    # We store the 'brightness' in the socket assigns
    {:ok, assign(socket, :brightness, 10)}
  end

  # 2. The Appearance (Render)
  def render(assigns) do
    ~H"""
    <div class="p-10">
      <h1 class="text-2xl">Front Porch Light</h1>
      <div class="bg-yellow-200 h-10 w-full" style={"width: #{@brightness}%"}></div>
      <p>Brightness: <%= @brightness %>%</p>
    </div>
    """
  end
end
```

## The Socket
The `socket` is the "State Container." 
It is a struct that holds all the data for this specific user. You don't modify it; you use `assign(socket, :key, value)` to create a **new** socket with updated data.

## Mount/3
This is called when the user first arrives. Its job is to:
1.  Check if the user is allowed to be here.
2.  Set the initial data (the **Assigns**).

## Render/1
This is called every time the data changes. It uses **HEEx** (HTML + Enumerable Elixir) to define what the browser should show.

## Why does this exist?
This separation exists to distinguish between **Data** (`mount`) and **Presentation** (`render`). By keeping them separate, LiveView can be incredibly efficient at updating only the parts of the page that actually changed.

## Why is it done this way? (Static vs. Dynamic)
LiveView is smart. When you compile your app, it looks at your `render` function and separates the "Static" HTML (the tags) from the "Dynamic" values (`@brightness`).
**Why?** So that when the brightness changes from 10 to 11, the server only sends the number "11" over the wire. The browser already knows the rest of the HTML.

## Why does this matter in real systems?
In real systems, **Bandwidth** and **Latency** matter. 
Because LiveView only sends "diffs," it works beautifully even on slow 3G mobile connections where a heavy JavaScript framework might take 10 seconds just to download.

---

### Reflection
Notice the `~H` sigil. This is the **HEEx** template. It is compiled code, not just a string. This means Phoenix can catch HTML errors (like unclosed tags) during compilation!
