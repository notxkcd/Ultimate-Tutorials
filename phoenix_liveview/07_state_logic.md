# Derived State vs. Stored State

As your LiveView grows, you will face a choice: **Should I store this piece of data, or should I calculate it on the fly?**

## The Difference
- **Stored State:** Data that changes based on user input or external events (e.g., `@brightness`).
- **Derived State:** Data that is a result of a calculation based on the stored state.

### Example: A Temperature Converter
```elixir
def mount(_params, _session, socket) do
  # We only STORE celsius
  {:ok, assign(socket, :celsius, 20)}
end

def render(assigns) do
  # We CALCULATE fahrenheit on the fly
  fahrenheit = (assigns.celsius * 9/5) + 32
  
  ~H"""
  <p>Celsius: <%= @celsius %></p>
  <p>Fahrenheit: <%= fahrenheit %></p>
  """
end
```

## Why does this exist?
Derived state exists to prevent **Out-of-Sync Bugs**. 
If you store both `@celsius` and `@fahrenheit`, you have to remember to update *both* every time the temperature changes. If you forget one, your UI shows conflicting information.

## Why is it done this way? (Pure Transformations)
Calculating derived state inside the `render` function (or a helper function) ensures that the UI is always a "Pure Transformation" of the stored data. It makes your code much easier to reason about.

## Why does this matter in real systems?
In real systems, **Data Consistency** is more important than micro-optimizations. 
It might feel "faster" to calculate something once and store it, but the cost of the bugs it causes is much higher. 

**Pro Tip:** If a calculation is very expensive (like a complex database aggregation), you can calculate it in `handle_params` or `handle_event` and store the result. But for simple math or string formatting, always derive it.

---

### Reflection
Think about a "User Profile" page. You might store `@first_name` and `@last_name`. You should derive `@full_name`. 
`full_name = "#{first_name} #{last_name}"`. 
This ensures that if the user changes their first name, their full name is updated automatically and correctly.
