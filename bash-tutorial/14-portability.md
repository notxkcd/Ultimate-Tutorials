# PHASE 14 — Portability & POSIX

There is a difference between a "Bash script" and a "Shell script." A shell script follows the POSIX standard (`/bin/sh`). A Bash script uses "Bashisms" (features only found in Bash).

### What is POSIX `sh`?
POSIX is the "lowest common denominator." If you write a script in POSIX `sh`, it will run on:
- Linux (using `dash` or `bash`)
- BSD
- Unix (Solaris, AIX)
- MacOS
- BusyBox (embedded systems, routers)

### Common Bashisms (Avoid these for portability)
- `[[ ... ]]` (Use `[ ... ]` instead)
- `function myfunc() { ... }` (Use `myfunc() { ... }` instead)
- Arrays
- `select` loops
- `source` (Use `.` instead)

### When portability matters
- You are writing a script for a public repository (GitHub).
- You are writing a system-level script (like an init script).
- You are working in a multi-OS environment.

### When portability is overrated
If you are writing a script for your own local Linux machine or a specific server where you **know** Bash is installed, use the Bash features. They make your life easier and your code more readable.

### Why should you care?
Because "it works on my machine" is the mark of an amateur. Knowing the limits of the standard `sh` makes you a more versatile developer.

### Why people get this wrong
They use `#!/bin/sh` as the shebang but use `[[ ... ]]` in the code. On many systems (like Debian/Ubuntu), `/bin/sh` is actually `dash`, which doesn't understand `[[`. The script will crash. **If you use Bash features, use `#!/bin/bash`.**

### Why this survived for decades
Because the Unix world is fragmented. The POSIX standard is the only thing that keeps it from falling into total chaos.
