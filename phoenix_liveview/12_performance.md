# Diff Tracking and Efficiency

We have said that LiveView is "efficient," but how efficient is it, and when does it slow down?

## How Diff Tracking Works
Inside your `~H` template, LiveView identifies "Dynamic Blocks."
```html
<div>
  <h1>Static Title</h1>
  <p><%= @dynamic_content %></p>
</div>
```
When `@dynamic_content` changes, LiveView sends a message like: `{"0": "New Content"}`. 
The browser knows exactly where "0" is and updates it.

## The "Large List" Problem
If you have a list of 1,000 messages and you add 1 new message:
- **Normal:** LiveView sends all 1,001 messages. This is slow.
- **Optimized (Temporary Assigns):** LiveView sends *only the 1 new message*.

```elixir
def mount(_params, _session, socket) do
  # We tell LiveView to "forget" the messages after rendering
  {:ok, socket, temporary_assigns: [messages: []]}
end
```

## Why does this exist?
Performance optimizations exist to handle **Scalability**. 
A LiveView with 10 variables is always fast. A LiveView with 10,000 items in a list needs careful management to keep the WebSocket traffic low.

## Why is it done this way? (Stateless Rendering)
By using `temporary_assigns`, you are telling the server: "Don't keep these items in your memory (RAM). Just send them to the browser once and then drop them."
**Why?** This allows a single server to handle thousands of users even if they are all looking at large amounts of data.

## Why does this matter in real systems?
In real systems, **Memory Usage** is the limit. 
If every user connection takes 10MB of RAM, you can only fit 100 users on a 1GB server. If you use `temporary_assigns` and keep the socket small (around 10KB), you can fit 100,000 users on that same server.

---

### Reflection
A professional LiveView developer always monitors the size of their "diffs." You can see this in the browser's Network tab. If a simple click is sending 100KB of data, you need to look at your `assigns` and your loops.
