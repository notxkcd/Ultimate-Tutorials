# PHASE 15 — Performance & Limits

Bash is slow. It's an interpreted shell designed to wait for humans to type. If you use it for the wrong tasks, you will be waiting a long time.

### The Forking Cost
Every time you run an external command (like `grep`, `sed`, `ls`, or even `$(...)`), Bash has to ask the kernel to create a new process. This is "forking."
```bash
# SLOW: 1000 forks
for i in {1..1000}; do
    echo $i | grep -o "."
done

# FAST: 1 fork (using a pipeline)
seq 1 1000 | grep -o "."
```

### Loops vs Pipelines
- **Loops** are processed by Bash. They are slow.
- **Pipelines** are processed by dedicated C programs (`grep`, `awk`, etc.) and the kernel's pipe buffer. They are fast.
**Rule of thumb: If you can do it with a pipeline, don't use a loop.**

### When Bash becomes slow
- **Large string manipulation:** Bash is bad at chopping up megabytes of text.
- **Heavy arithmetic:** Bash only does integer math, and it does it slowly.
- **Deeply nested loops:** Just don't.

### Knowing when to stop
If you are trying to optimize a Bash script by writing a C extension, you have failed. The moment you need performance for complex logic, rewrite the script in Go, Rust, or Python.

### Why does this exist?
It exists because of the overhead of the "Everything is a process" model. It's a trade-off: you get modularity and flexibility, but you pay a performance tax on process creation.

### Why should you care?
Because a script that takes 10 minutes to run is a script that nobody wants to use. Understanding where the bottlenecks are (usually external command calls inside loops) lets you write scripts that feel "snappy."

### Why this tool survived for decades
Because for most automation tasks (backups, file movement, service restarts), the performance of the shell is not the bottleneck—the disk or the network is. For those tasks, Bash is fast enough.
