# PHASE 5 — Control Flow

Bash control flow is where the syntax starts to look like ancient hieroglyphs. It's ugly, but it's based on the exit codes we talked about in Phase 1.

### `if` statements
In Bash, `if` doesn't check if something is "true" in a boolean sense. It checks if a command returned `0`.
```bash
if grep "error" log.txt; then
    echo "Errors found!"
fi
```

### The `test` command and `[`
To compare strings or numbers, we use the `[` command (which is actually a program).
```bash
if [ "$name" = "Luke" ]; then
    echo "Hello Luke"
fi
```

### `[[` vs `[`
Always use `[[` if you are writing for Bash. It's a "built-in" that is smarter than `[`:
- It doesn't break on empty variables.
- It supports pattern matching (`== *pattern*`).
- It uses `&&` and `||` for logic.

### Loops: `for` and `while`
```bash
# Iterating over files
for file in *.txt; do
    echo "Processing $file"
done

# While something is true
while ping -c 1 8.8.8.8; do
    echo "Internet is up"
    sleep 60
done
```

### Why does this exist?
Control flow is how a script makes decisions. Without it, you just have a list of commands.

### Why is it done this way?
The `if command; then` structure is very powerful. It means you don't need a separate "file exists" function; you just use a program that checks if a file exists and returns 0 or 1.

### Why should you care?
Because this is how you make your scripts robust. You check if a directory exists before you try to `cd` into it. You check if a download succeeded before you try to extract it.

### Why Bash syntax looks cursed
Because it was built piecemeal over decades. `[` is literally a program on your disk (try `ls /usr/bin/[`). To keep it looking like an expression, the programmers made it require a closing `]`. It's a hack that became a standard.

### Why this is dangerous
Forgetting spaces. `[ $a=$b ]` will always be true because Bash sees it as one long string. You **must** have spaces: `[[ "$a" == "$b" ]]`.

### When this is a bad idea
Don't use `for i in $(ls)`. It will break on spaces in filenames. Use `for i in *`.
