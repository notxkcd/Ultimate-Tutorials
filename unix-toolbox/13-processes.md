# PHASE 13 — ps, top, htop (Process Reality)

Your computer is a hive of activity. Thousands of processes are competing for CPU and memory. You need to be the judge.

### ps (Process Status)
`ps` gives you a snapshot of current processes.
```bash
ps aux  # Show every process running as every user
```
Pipe this into `grep` to find a specific one:
```bash
ps aux | grep nginx
```

### top and htop
`top` is the standard dashboard. `htop` is the better, interactive version.
- **htop** lets you scroll, search (`/`), and kill (`F9`) processes without typing PIDs. It shows you your CPU cores and memory in a way that actually makes sense.

### Killing processes responsibly
Don't just `kill -9`. 
- `kill [PID]`: Sends `SIGTERM`. It asks the process to save its work and shut down.
- `kill -9 [PID]`: Sends `SIGKILL`. It forces the kernel to delete the process immediately. Use this only if the process is unresponsive.

### Why does this exist?
Because a "hung" application is a waste of resources. You need to be able to identify which process is eating your CPU and stop it.

### Why is it done this way?
Processes are organized in a hierarchy (Parent/Child). `ps` and `htop` show you that tree.

### Why should you care?
Because "my computer is slow" is a problem you can solve. You don't restart; you find the offender and deal with it.

### Why system awareness matters
Knowing that `systemd` or `init` is PID 1, and that every other process is a child of it, is fundamental to understanding how Unix works. It’s not just "apps running"; it’s a managed tree of execution.
