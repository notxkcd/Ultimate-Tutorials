# PHASE 12 — Signals & Job Control

Bash scripts don't run in a vacuum. Users can press Ctrl+C, the system can shut down, or a parent process can kill your script. You need to handle these "signals."

### Common Signals
- **SIGINT (2)**: Interrupt (Ctrl+C).
- **SIGTERM (15)**: Terminate (Standard "kill" signal).
- **SIGKILL (9)**: Immediate death (cannot be ignored).

### The `trap` command
You can "catch" a signal and run code before the script dies.
```bash
cleanup() {
    echo "Caught signal! Cleaning up..."
    rm -f "$LOCKFILE"
    exit 1
}

trap cleanup SIGINT SIGTERM
```

### Background Jobs
- `&` : Run a command in the background.
- `jobs`: List background jobs.
- `fg`: Bring a job to the foreground.
- `wait`: Wait for all background jobs to finish.

```bash
# Running two things in parallel
backup_db &
backup_files &
wait
echo "Both backups done"
```

### Why does this exist?
Signals exist to provide a standard way for processes to talk to each other. Job control exists so you can do more than one thing at a time.

### Why is it done this way?
Signals are "asynchronous." They can happen at any time. The `trap` command is the shell's way of saying "if this happens, stop what you're doing and run this function first."

### Why Ctrl+C works
When you press Ctrl+C, the terminal driver sends a `SIGINT` to every process in the foreground group. Most programs are programmed to exit when they see this. Bash scripts will exit unless you `trap` it.

### Why should you care?
Because if your script creates temporary files or locks, you **must** clean them up even if the user kills the script. `trap` is the only way to ensure your script is a "good citizen."

### When this is a bad idea
Don't `trap` SIGKILL. You can't. The kernel won't let you. Also, don't write a `trap` that takes 30 seconds to run. If a user sends a signal, they want the program to die soon. Keep your cleanup fast.
