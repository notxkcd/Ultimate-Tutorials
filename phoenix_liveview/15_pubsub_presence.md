# PubSub and Presence: Multi-User Real-time

LiveView becomes truly magical when multiple users interact with the same data at the same time. This is powered by **Phoenix PubSub** and **Presence**.

## 1. PubSub (The Broadcaster)
PubSub allows one process to send a message to many other processes.
- **Scenario:** One user posts a comment.
- **Action:** The server saves the comment and broadcasts `{:comment_created, comment}`.
- **Result:** Every other user currently looking at that post sees the new comment appear instantly.

## 2. Presence (The Tracker)
Presence answers the question: **"Who is here right now?"**
- It tracks users across a cluster of servers.
- It handles users connecting, disconnecting, or having multiple tabs open.

## Why does this exist?
These patterns exist to provide **Social Connectivity**. 
Modern apps are not "Solo" experiences. Whether it's a shared shopping cart, a collaborative document, or a simple chat room, users expect to see what others are doing in real-time.

## Why is it done this way? (The "Handle Info" Hook)
When a PubSub message arrives at a LiveView process, it triggers a `handle_info/2` callback.
```elixir
def handle_info({:comment_created, comment}, socket) do
  # Update the list of comments in the assigns
  {:noreply, update(socket, :comments, fn list -> [comment | list] end)}
end
```
**Why?** `handle_info` is the standard BEAM way for a process to receive "out-of-band" messages from the rest of the system.

## Why does this matter in real systems?
In real systems, **Consistency at Scale** is the hardest problem. 
Phoenix PubSub and Presence are distributed by default. They use the power of the BEAM's "Distributed Erlang" to work across a hundred servers as if they were one. You can build a global chat app that scales to millions of users without ever needing to touch a complex message broker like Redis or Kafka.

---

### Reflection
Think about a "Live Sports Score" app. 
1. One central process receives the score update from a data feed.
2. It broadcasts the update via PubSub.
3. 500,000 LiveView processes receive the message and update their respective browsers.
This is the architecture of a professional, production-grade real-time system.
