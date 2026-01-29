# PHASE 12 — Isolates

If Dart is single-threaded, how do we use multi-core processors? The answer is **Isolates**.

### What are Isolates?
Isolates are like separate little boxes of Dart code running in parallel. Unlike threads in C++ or Java, Isolates **do not share memory**. They can only talk to each other by sending messages.

### Why this exists?
Shared memory is the source of 99% of bugs in multi-threaded programming. Deadlocks, race conditions, and "mysterious crashes" happen because two threads tried to change the same variable at the same time. Isolates eliminate this entire category of bugs.

### How they differ from threads
In a threaded language, you have to use "Locks" or "Mutexes" to protect your data. In Dart, you just send a copy of the data to the other Isolate. It’s "Share by communicating," not "Communicate by sharing."

### When Isolates matter
- Image processing.
- Encrypting large files.
- Searching through a massive database.
- Anything that takes more than 16ms and would cause "jank" in a UI.

### When they are overkill
Don't use an Isolate for a simple network call or a small file read. The overhead of spawning an Isolate and copying the data back and forth is often more expensive than just running it on the main event loop.

### Why this is annoying
Passing data between Isolates can be slow for very large objects because everything has to be copied (unless you use `TransferableTypedData`). It makes parallel programming feel "heavy."
