# The Lifecycle of a Connection

A common source of confusion for beginners is that `mount` is actually called **twice**. 

## The "Double Mount"
1.  **The Static Request (HTTP):**
    - The user visits the URL.
    - `mount` is called.
    - `render` is called.
    - The server sends a complete HTML page to the browser.
    - **Why?** So the user sees something instantly, and search engines (SEO) can read the page.
2.  **The Live Request (WebSocket):**
    - The browser's JS (LiveView.js) sees the special HTML.
    - It opens a WebSocket connection.
    - `mount` is called **again** inside a new, persistent process.
    - **Why?** To establish the permanent "State" that will live as long as the user is on the page.

## Detecting the state
You can check if the current request is "connected" (the WebSocket part) or not:
```elixir
def mount(_params, _session, socket) do
  if connected?(socket) do
    # Start a timer, subscribe to a topic, etc.
  end
  {:ok, assign(socket, :brightness, 10)}
end
```

## Why does this exist?
This "Double Mount" exists to give you the best of both worlds: **The speed of a static site** and **The power of a real-time app**.

## Why is it done this way? (Progressive Enhancement)
By rendering a static page first, your app works even if the user has a slow connection or a browser that struggles with WebSockets. The page appears instantly, and then "comes alive" a few milliseconds later.

## Why does this matter in real systems?
In real systems, **Perceived Performance** is more important than actual performance. 
Users hate "loading spinners." Because LiveView renders the static HTML first, the user sees the page content immediately. They don't have to wait for a 2MB JavaScript bundle to download and execute before they can see the text.

---

### Reflection
Think about a page that shows a live stock price. 
- On the first mount (Static), you show the last known price from the database.
- On the second mount (Live), you start a process that listens for price updates. 
This ensures the page is useful from the very first millisecond.
