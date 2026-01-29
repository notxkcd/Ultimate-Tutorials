# Controllers: The Coordinators

If the Router is the map, the **Controller** is the destination. Its job is to coordinate the response.

File: `lib/amethyst_web/controllers/page_controller.ex`

```elixir
defmodule AmethystWeb.PageController do
  use AmethystWeb, :controller

  def home(conn, _params) do
    # 1. Coordinate with the Core (Optional for now)
    message = "Welcome to Amethyst"
    
    # 2. Render the View
    render(conn, :home, message: message)
  end
end
```

## The Anatomy of a Controller Action
Every controller function takes two arguments:
1.  `conn`: The connection struct (the state of the request).
2.  `params`: A map of the data sent by the user (URL parameters, form data, etc.).

## Why does this exist?
The Controller exists to **Translate** between the web and your logic.
- It takes web data (like `params["id"]`).
- It calls your business logic (like `Accounts.get_user(id)`).
- It decides what to show the user (HTML, JSON, or a Redirect).

## Why is it done this way? (Skinny Controllers)
You will often hear the advice: **"Keep your controllers skinny."**
**Why?** Because a controller is hard to test in isolation. You have to mock the connection, the session, and the headers. Your business logic, however, is easy to test. By keeping the controller "skinny" and the business logic in the "Core," you make your app much more maintainable.

## Why does this matter in real systems?
In a large app, a controller action should ideally be 5-10 lines of code. 
If a controller action is 100 lines long, it usually means you are doing business logic (like calculating a discount or validating an email) inside the web layer. This is a "Code Smell" that leads to bugs and makes it impossible to reuse that logic elsewhere.

---

### Reflection
Think about the `render/3` function. It doesn't return HTML; it returns a `conn` with the HTML inside its body. Everything in Phoenix is about transforming that `conn`.
