# Handling Disconnects and Crashes

LiveView is "Self-Healing." But to build professional apps, you must understand how this healing works.

## Scenario 1: The Network Fails (Tunnel/Elevator)
1.  The WebSocket connection drops.
2.  **LiveView.js** instantly notices.
3.  It adds a `phx-loading` class to your UI (you can use this to show a "Connecting..." spinner).
4.  It automatically tries to reconnect in the background.
5.  When the connection returns, it **remounts** the LiveView.

## Scenario 2: The Process Crashes (Bug)
1.  Something in your code throws an error.
2.  The BEAM process dies instantly.
3.  The browser sees the connection close.
4.  It instantly reconnects.
5.  A brand new process is started.

## Why does this exist?
This exists to provide **Resilience**. 
In a traditional JavaScript app, if a piece of code crashes, the page often becomes "frozen" or "zombie-like" until the user manually refreshes. LiveView ensures the app is always "fresh."

## Why is it done this way? (Stateless URLs)
Because LiveView remounts on every reconnect, it is vital that your **URL** holds the important state (like the current page or filters).
**Why?** So that when the user reconnects, the `mount` function can read the URL and return the user to exactly where they were.

## Why does this matter in real systems?
In real systems, **User Trust** is fragile. 
If a user is halfway through a complex form and the app "freezes," they will leave. If the app "blinks" for a second and then restores their data, they will stay. 

**Master Tip:** Use `phx-connected` and `phx-disconnected` classes in your CSS to give users a clear visual cue when they are offline. This transparency builds trust.

---

### Reflection
Think about "Let it Crash." In LiveView, a crash is just a "forced refresh." If your `mount` function is fast and reads from the URL, the user might not even notice a crash happened. This is the ultimate form of fault tolerance.
