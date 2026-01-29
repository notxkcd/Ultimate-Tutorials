# PHASE 8 — Exit Codes & Error Handling

Bash is a "optimistic" language. By default, if a command fails, Bash just moves on to the next line. This is how systems get destroyed.

### The "Fail Fast" settings
Put these at the top of every script:
```bash
set -e # Exit immediately if a command fails
set -u # Exit if you try to use an uninitialized variable
set -o pipefail # If a command in a pipe fails, the whole pipe fails
```

### Checking codes manually
Sometimes you want to handle an error instead of just exiting.
```bash
if ! backup_command; then
    echo "Backup failed! Notifying admin..."
    notify_admin
fi
```

### The `trap` command
Use `trap` to run a cleanup function when the script exits or is killed.
```bash
cleanup() {
    rm -f "$temp_file"
}
trap cleanup EXIT
```

### Why does this exist?
Error handling exists because the real world is messy. Disks get full, networks go down, and files disappear.

### Why is it done this way?
Bash's default behavior is "keep going." This was useful in 1975 when you were typing interactively. It is a disaster in 1975 (and 2025) for scripts. `set -e` changes the mode to "don't proceed on failure."

### Why should you care?
Because a script that fails silently is worse than a script that crashes. If your backup fails but your script then proceeds to "delete old files," you've just lost everything.

### Why error handling in Bash is subtle
`set -e` is not perfect. It doesn't work inside some subshells or complex `if` statements. You still have to pay attention.

### When set -e will betray you
Some commands return a non-zero exit code even when they "succeed" (like `grep` returning 1 when it doesn't find a match). If you have `set -e` on, your script will die. You have to handle these cases: `grep "pattern" file || true`.
