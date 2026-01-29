# Supervisor Trees: Designing for Failure

If a GenServer is a "worker," a **Supervisor** is a "manager." 

A Supervisor's only job is to start its workers and watch them. If a worker crashes, the Supervisor restarts it.

## The Supervision Tree
Applications are organized into "Trees." 
- At the top is the main Application Supervisor.
- It might supervise several "Sub-Supervisors."
- Those Sub-Supervisors watch individual "Workers" (GenServers).

## Restart Strategies
Supervisors can be configured with different strategies for when a worker dies:
1. **One for One:** If one worker dies, only that one is restarted. (The most common).
2. **One for All:** If one worker dies, *all* workers under this supervisor are restarted. (Use this if they all depend on each other).
3. **Rest for One:** If a worker dies, only the workers started *after* it are restarted.

## Why does this exist?

Supervision trees exist to provide **Predictable Recovery**. 

In most languages, if an app gets into a "bad state," you have to reboot the whole thing. In Elixir, we reboot only the smallest possible piece. This ensures that a single bug in one part of your app doesn't cause a cascade of failures elsewhere.

## Why is it done this way? (The "Clean Slate" Principle)

When a process crashes, it takes its (possibly corrupted) memory with it. When the Supervisor restarts it, the process starts with a **clean, initial state**. 

This is the secret to Elixir's legendary uptime. Most bugs are temporary; a fresh start with clean data usually fixes them instantly.

## Why does this matter in real systems?

Imagine you are talking to an external API (like Stripe or AWS). Sometimes the request fails because of a network glitch. 
Instead of writing complex "Retry" logic with `try/catch`, you can just let the process crash. The Supervisor will restart it, it will try the request again, and this time it will likely succeed. 

You've built a "self-healing" system without writing a single line of error-handling code.

---

### Reflection
Think about the hierarchy of a company. If a worker gets sick, the manager finds a replacement. If a manager gets sick, the director finds a replacement. This is exactly how Elixir applications are structured. The higher up the tree you go, the more stable the processes must be.
