# Form Events and Validations

Forms are the most complex part of the web. LiveView simplifies them by making the "Feedback Loop" near-instant.

## The Two Key Form Bindings
1.  **`phx-change`:** Sends an event every time an input changes (great for real-time validation).
2.  **`phx-submit`:** Sends an event when the form is submitted.

File: `lib/lumina_web/live/light_live.ex` (Adding a slider)

```elixir
def render(assigns) do
  ~H"""
  <div class="p-10">
    <!-- ... previous code ... -->

    <form phx-change="update-brightness" class="mt-4">
      <label>Manual Control</label>
      <input type="range" min="0" max="100" name="brightness" value={@brightness} />
    </form>
  </div>
  """
end

def handle_event("update-brightness", %{"brightness" => b}, socket) do
  # Params from forms are always strings, so we convert to integer
  {val, _} = Integer.parse(b)
  {:noreply, assign(socket, :brightness, val)}
end
```

## Why does this exist?
Form events exist to provide **Instant Feedback**. 
Instead of the user filling out 20 fields, clicking "Submit," and then being told they made a mistake on field #2, you can tell them the *moment* they finish typing.

## Why is it done this way? (The Payload)
The second argument to `handle_event` is the **Payload**. 
For forms, it is a Map of the form data. 
**Why?** Because LiveView collects all the inputs in the form and sends them together. This ensures that the server always has the complete state of the form.

## Why does this matter in real systems?
In real systems, **Data Integrity** and **UX** are paramount. 
Using `phx-change` for real-time validation allows you to check things like:
- "Is this username already taken?"
- "Is this credit card number valid?"
- "Is this password strong enough?"
This makes your app feel modern, fast, and high-quality.

---

### Reflection
Think about the "Manual Control" slider. Even though we are sending an event to the server on every tiny movement of the slider, LiveView is efficient enough that it feels perfectly smooth to the user. This is the power of optimized diffs.
