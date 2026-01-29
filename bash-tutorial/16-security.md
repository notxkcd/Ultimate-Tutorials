# PHASE 16 — Security & Footguns

Bash is a power tool without a safety guard. It is very easy to write a script that works perfectly until it hits an edge case and destroys the system.

### `eval` (The Nuclear Option)
`eval` takes a string and runs it as a command. 
**NEVER use `eval` on untrusted input.** 
If a user passes `$(rm -rf /)` as an argument and you `eval` it, you're done. There is almost always a better way to do what you want without `eval`.

### Unquoted Variables (The "Space" Disaster)
```bash
dir="/tmp/my folder"
rm -rf $dir # Bash runs 'rm -rf /tmp/my' and 'rm -rf folder'
```
Always use `"$dir"`.

### The `rm` Disaster
```bash
rm -rf "$TARGET_DIR/"*
```
If `$TARGET_DIR` is empty, this becomes `rm -rf /*`. **Check if variables are empty before using them in destructive commands.**

### sudo misuse
Don't put `sudo` inside your script if you can avoid it. Let the user run the script with `sudo`. This makes it clear that the script is doing something privileged.

### Why does this exist?
Because the shell was designed for trusted users in a collaborative environment. It doesn't have a "sandbox." It assumes you know what you are doing.

### Why should you care?
Because your scripts might be run by other people, or by `root`. A security hole in a Bash script is just as dangerous as a hole in a C program.

### Why Bash scripts destroy systems
Because they are often written by people who "just want it to work" and don't think about edge cases like spaces in filenames, empty variables, or malicious input.

### How to be safe
1. **Use `shellcheck`.** It is a linter that finds 99% of these mistakes.
2. **Use `set -euo pipefail`.**
3. **Double quote everything.**
4. **Be paranoid.**
