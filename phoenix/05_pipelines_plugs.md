# Pipelines & Plugs

We saw `pipeline :browser` in the previous section. But what is a **Plug**?

A Plug is the fundamental building block of the Phoenix web layer. It is a simple concept: **A function that takes a connection (`conn`) and returns a connection.**

## The Pipeline
Think of a pipeline as an **Assembly Line**. 
- The `conn` starts at the beginning.
- Each `plug` adds something or checks something.
- If a plug fails (e.g., "Not Logged In"), it "halts" the assembly line and sends a response immediately.

## Custom Plugs
You can write your own plugs! For example, a plug that adds a custom header:

File: `lib/amethyst_web/plugs/custom_header.ex`

```elixir
defmodule AmethystWeb.Plugs.CustomHeader do
  import Plug.Conn

  def init(options), do: options

  def call(conn, _opts) do
    put_resp_header(conn, "x-powered-by", "Amethyst")
  end
end
```

To use it, you just add `plug AmethystWeb.Plugs.CustomHeader` to your pipeline in the Router.

## Why does this exist?
Pipelines exist to **Share Logic** between routes. 
Instead of checking "Is this user an admin?" inside 50 different controller functions, you write one `AdminPlug` and put it in an `:admin` pipeline in your Router.

## Why is it done this way? (Immutable Conn)
The `conn` struct is **Immutable**. 
**Why?** In many other languages, a "Request" object is a glob of global state that can be changed by anyone at any time. This leads to bugs.
In Phoenix, every plug must return a *new* `conn`. This makes the flow of your web request 100% predictable. You can trace exactly how the `conn` changed from the start of the pipeline to the end.

## Why does this matter in real systems?
In high-security or high-performance systems, you need to be certain about what happens to a request. 
Plugs allow you to build "Middlewares" that are fast, testable, and reusable. Whether you are adding CORS headers, rate-limiting, or session management, the "Plug" is always the answer.

---

### Reflection
A "Controller" is actually just a Plug! The Router calls the controller at the end of the pipeline. In Phoenix, it's "Plugs all the way down."
