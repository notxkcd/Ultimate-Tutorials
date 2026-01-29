# Isolation and Stability: LiveView Processes

One of the most powerful things about LiveView is that **One User = One Process**.

## The Architecture
When you open a LiveView page:
1.  The BEAM VM spawns a new, lightweight **Process** (a GenServer) just for you.
2.  This process has its own memory (heap).
3.  This process lives as long as your browser tab is open.

## Isolation
If you write a bug that causes your LiveView to crash (like dividing by zero), **only your process dies**. 
- The other 10,000 users on the site don't even notice.
- The server doesn't go down.
- Your browser simply sees the connection drop and instantly tries to reconnect.

## Why does this exist?
This model exists to provide **Fault Tolerance**. 
In a traditional Node.js or Ruby app, a memory leak or an unhandled exception in one request can sometimes affect other requests or even crash the entire server. In Elixir, every user is in their own "padded room."

## Why is it done this way? (The Erlang Legacy)
Elixir was built on Erlang, a language designed for telephone switches that *never* go down. LiveView takes that same "Let it Crash" philosophy and applies it to the web. 

## Why does this matter in real systems?
In real systems, **Uptime** is everything. 
Because each user is a process, you can perform maintenance on your site (like upgrading code) by gradually moving users to new processes. It also makes debugging easier: if a specific user is having a problem, you can look at the state of *their* specific process without being distracted by everyone else.

---

### Reflection
Open your dashboard (`/dashboard`) and look at the "Processes" tab. Every time you open your site in a new tab, you will see a new process appear. This is the "Engine" of LiveView's reliability.
