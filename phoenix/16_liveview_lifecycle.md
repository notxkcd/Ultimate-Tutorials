# The LiveView Lifecycle

A LiveView is a **Process**. Just like the GenServers we learned about in the Elixir tutorial, a LiveView stays alive as long as the user is on the page.

## The Lifecycle Steps
1.  **Mount:** The process is born. You set up the initial data.
2.  **Handle Params:** The URL changed (e.g., from `/posts/1` to `/posts/2`). You update the state based on the new ID.
3.  **Render:** The UI is drawn (or redrawn).
4.  **Handle Event:** The user did something (clicked a button, typed in a form). You update the state.
5.  **Terminate:** The user left the page. The process dies.

## Why does this exist?
This lifecycle exists to provide **Predictability**. 
By having a strictly defined set of "Hooks," LiveView ensures that your UI always reflects your data. You don't have to manually "update the DOM" or "query for elements"—you just update the `socket.assigns`.

## Why is it done this way? (The "Socket" Struct)
In a Controller, we use `conn`. In a LiveView, we use `socket`.
**Why?** Because a `conn` is for a one-time request/response. A `socket` represents a **Persistent Connection**. It is the "box" that holds all your state for the duration of the user's visit.

## Why does this matter in real systems?
In real systems, you often have **Collaborative Features**. 
Imagine two people editing the same document. 
1. User A sends an event.
2. The server updates the database.
3. The server uses **Phoenix PubSub** to tell *every other LiveView process* that the data changed.
4. User B's LiveView automatically updates their screen.

Because LiveViews are processes, they are incredibly good at "talking" to each other. This is why Phoenix is the world leader for building real-time dashboards and collaboration tools.

---

### Reflection
Think about the difference between `handle_params` and `handle_event`. 
- `handle_params` is for changes coming from the **URL**.
- `handle_event` is for changes coming from the **User Interface**.
Separating these two types of input keeps your logic clean and makes your app easy to navigate.
