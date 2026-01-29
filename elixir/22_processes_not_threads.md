# Processes: Not OS Threads

This is where the magic of Elixir (and Erlang) truly begins. 

Most languages use "Threads" for concurrency. Threads share memory, take up a lot of resources (about 1-2MB each), and are managed by the Operating System.

Elixir uses **Processes**.

## What is a BEAM Process?
- **Lightweight:** A process starts with only ~2KB of memory. You can easily run 1,000,000 processes on a laptop.
- **Isolated:** One process crashing cannot kill another process. They share nothing.
- **Managed by the VM:** The BEAM has its own "scheduler." It handles the processes so the Operating System doesn't have to.

## Spawning a Process
The most basic way to start a process is with `spawn`.
```elixir
spawn(fn -> IO.puts("Hello from the other side!") end)
```
This function returns a **PID** (Process Identifier). The code inside `fn -> ... end` runs in its own little world, separate from the rest of your program.

## Why does this exist?

We use processes for **Isolation**. 

In most languages, if a thread has an error (like "Divide by Zero"), it can crash the whole program.
In Elixir, we put every "risky" or "independent" task into its own process. If that task fails, only that tiny process dies. The rest of your app keeps running.

## Why is it done this way? (Concurrency vs. Parallelism)

- **Concurrency** is about *dealing* with many things at once (managing 10,000 user connections).
- **Parallelism** is about *doing* many things at once (using 8 CPU cores to render a video).

The BEAM process model is the best in the world at **Concurrency**. It treats every user connection, every background task, and every timer as an independent "life" (process). This makes the system incredibly responsive.

## Why does this matter in real systems?

Imagine you are building a social media site.
1. A user uploads a photo.
2. You need to resize the photo (slow).
3. You need to send a notification to their friends (could fail).

In a traditional app, the user has to wait for all of this to finish.
In Elixir, you `spawn` a process for the resizing and `spawn` another for the notification. The user's web request finishes instantly, and the "heavy lifting" happens safely in the background.

---

### Reflection
Open IEx and type `self()`. This returns the PID of the current IEx session. You are always inside a process in Elixir! Everything is a process.
