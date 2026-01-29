# PHASE 2 — ripgrep (rg)

I am skeptical of "modern" tools, but `ripgrep` (the command is `rg`) is the real deal. It is a faster, smarter version of `grep` written in Rust.

### rg vs grep
If `grep` is a scout, `rg` is a satellite-guided strike. 
- It is significantly faster.
- It respects your `.gitignore` by default.
- It skips hidden files and binary files by default.

### Searching Codebases
In a directory full of code, `rg` is king:
```bash
rg "function_name"
```
It will find the string in your source code but ignore the `node_modules` or `.git` folders that usually clog up `grep`.

### Why does this exist?
It exists because modern projects are full of junk (caches, dependencies, version control) that we almost never want to search. `grep` is "dumb" and searches everything; `rg` is "smart" and searches what matters.

### Why is it done this way?
It’s built for the "developer workflow." It defaults to what you usually want, meaning you type fewer flags.

### Why this tool beats reinventing the wheel
It uses an extremely optimized regex engine that is faster than `grep`, `ag` (The Silver Searcher), or `ack`. On large codebases, the speed difference is not just noticeable; it's transformative.

### When ripgrep is the better choice
- Searching through a Git repository.
- Searching through very large directories where you want to ignore binary junk.

### When grep is still fine
- In simple shell scripts where you want maximum portability (not every system has `rg`).
- When you **actually** want to search everything, including hidden files and `.gitignore`'d files.
