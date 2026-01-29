# PHASE 13 — Performance & Limits

`sed` is fast, but it’s not magic. Because it was designed for a world with no memory, it is extremely efficient, but it has boundaries you shouldn't cross.

### Streaming Efficiency
`sed` is O(N). It doesn't care if the file is 1KB or 1TB. It only ever holds one line (and the hold space) in memory. This makes it faster than almost any other editor for large files.

### Memory Behavior
The only way to make `sed` "slow" or "heavy" is by using the `H` (append to hold space) or `N` (append to pattern space) commands to create a massive buffer. If you try to load a 1GB file into the pattern space using `N`, `sed` will crash or crawl.

### When sed becomes unreadable
This is the most common "limit." A `sed` script that uses multiple branches, labels, and hold space operations is technically "optimized," but it is a nightmare to maintain. 

### Why should you care?
Because you should always use the fastest tool for the job. If you just need to swap two strings in a 50GB log, `sed` will finish while `python` is still initializing its regex engine.

### When to stop
- If your `sed` script is over 10 lines.
- If you are doing math.
- If you are parsing structured data (JSON, XML).
- If you have more than two labels/branches.
At this point, you have exceeded the "practical limit" of the tool. Switch to `awk` or a general-purpose language.

### Why this is painful
There is no profiler for `sed`. If your script is slow, it's usually because of a "catastrophic backtracking" regex, not the tool itself. But debugging that in a `sed` script is like trying to fix a watch while wearing oven mitts.
