# PHASE 16 — Performance & Practicality

Dart is unique because it can be both an interpreted language and a compiled one.

### JIT vs AOT
- **JIT (Just-In-Time):** Used during development. The code is compiled as it runs. This allows for "Hot Reload" where you change code and see the result instantly without restarting.
- **AOT (Ahead-Of-Time):** Used for production. The code is compiled into a standalone machine code binary before you ship it. It starts instantly and runs fast.

### Startup Time
Because of AOT compilation, Dart programs start almost as fast as C++ programs. This is why it’s great for CLI tools. There’s no "warming up" period like in Java or Python.

### Memory Behavior
Dart uses a generational garbage collector. It’s very fast at cleaning up "short-lived" objects (like the thousands of widgets created every second in a Flutter app). However, it can still use a lot of memory if you aren't careful with large collections or long-lived objects.

### Where Dart performs well
- UI rendering (high frame rates).
- I/O bound tasks (web servers, scripts).
- Small to medium sized CLI tools.

### Where it doesn’t
- Heavy numerical crunching (it's fast, but not "C fast").
- Very low-memory environments (the runtime still has some overhead).

### Why does this exist?
The JIT/AOT split exists because developers want speed while coding (Hot Reload) and users want speed while using (instant startup).

### Why should you care?
Knowing the difference helps you understand why your development environment feels different from your production binary. Always test your performance on a production build (`dart compile exe`), not in development mode.
