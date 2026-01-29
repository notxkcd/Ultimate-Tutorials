# The Connection (conn) Struct

The `conn` struct is the heart of every web request in Phoenix. It is an instance of `Plug.Conn`.

## What's inside the `conn`?
You can think of the `conn` as a "Snapshot" of the request/response cycle.
- `host`: The domain (e.g., "example.com").
- `method`: The HTTP verb (e.g., "GET").
- `params`: The user's input.
- `req_headers`: What the browser sent.
- `resp_body`: What we are sending back.
- `status`: The HTTP status code (e.g., 200, 404).

## Interacting with the `conn`
You never modify the `conn` directly. You use helper functions:
```elixir
conn
|> put_flash(:info, "Welcome back!")  # Add a message
|> put_status(200)                    # Set status
|> render(:home)                      # Render HTML
```

## Why does this exist?
The `conn` struct exists to **Eliminate Global State**. 
In many other frameworks, the "Request" and "Response" are separate objects, or worse, they are globally accessible. This makes it hard to see how a request is being changed. 
In Phoenix, the `conn` is passed explicitly from function to function.

## Why is it done this way? (Traceability)
Because the `conn` is passed as an argument, you can always see exactly where a piece of data came from. 
If your response has the wrong status code, you can look at the sequence of functions that handled the `conn` and find exactly which one set that status.

## Why does this matter in real systems?
In high-concurrency systems, "State" is the enemy of "Scalability." 
By putting all the state for a request into a single, immutable `conn` struct, Phoenix ensures that different requests never accidentally interfere with each other. It also makes testing a breeze—you can create a "fake" `conn`, pass it to a controller, and check the `conn` that comes out the other side.

---

### Reflection
Open IEx and type `h Plug.Conn`. Look at the fields. It’s a very honest struct—it doesn't hide anything from you. This transparency is why Phoenix is so easy to debug.
