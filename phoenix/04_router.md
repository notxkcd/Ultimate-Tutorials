# The Router: The Map of Your App

The Router is the first place we write code. It is the "Traffic Controller" of your application.

File: `lib/amethyst_web/router.ex`

```elixir
defmodule AmethystWeb.Router do
  use AmethystWeb, :router

  pipeline :browser do
    plug :accepts, ["html"]
    plug :fetch_session
    plug :fetch_live_flash
    plug :put_root_layout, html: {AmethystWeb.Layouts, :root}
    plug :protect_from_forgery
    plug :put_secure_browser_headers
  end

  scope "/", AmethystWeb do
    pipe_through :browser

    get "/", PageController, :home
  end
end
```

## Anatomy of a Route
Look at this line: `get "/", PageController, :home`
1.  `get`: The HTTP Verb.
2.  `"/"`: The URL path.
3.  `PageController`: The destination module.
4.  `:home`: The function (action) inside that module.

## Why does this exist?
The Router exists to provide an **Explicit Map**. You should be able to look at this one file and know exactly what every URL in your application does. There are no hidden "auto-routing" rules here.

## Why is it done this way? (Explicit Scopes)
Notice the `scope "/", AmethystWeb do`. 
**Why?** This tells Phoenix that all controllers inside this block belong to the `AmethystWeb` namespace. It allows you to group routes together (e.g., an `/admin` scope or an `/api` scope) and apply different security rules to each.

## Why does this matter in real systems?
In a large production app, you might have hundreds of routes. 
By using `scopes` and `pipelines`, you can ensure that your `/api` routes never try to set browser cookies, and your `/admin` routes always check for an admin password. It makes your security model visible and easy to audit.

---

### Reflection
A common mistake is putting too much logic in the router. The router should only answer two questions: 
1. "Who are you?" (Pipelines)
2. "Where are you going?" (Scopes/Routes)
It should never know *how* to process a request.
