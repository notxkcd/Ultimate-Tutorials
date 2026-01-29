# PHASE 11 — Subshells & Command Substitution

Sometimes you need to take the output of a command and use it as an argument or a variable. Or you want to run a group of commands without affecting your current environment.

### Command Substitution: `$(...)`
This runs a command and replaces itself with the output of that command.
```bash
now=$(date +%Y-%m-%d)
echo "Today is $now"

# Using it directly as an argument
rm $(find . -name "*.tmp")
```
*Note: Avoid the old backtick syntax `` `...` ``. It's harder to nest and less readable.*

### Subshells: `(...)`
Commands inside parentheses run in a separate process. Changes made there (like `cd` or changing a variable) do not affect the main script.
```bash
(
    cd /tmp
    touch a_file
)
# We are still in the original directory here
```

### Why does this exist?
Command substitution exists because you need to capture the "result" of a program's work. Subshells exist to provide "isolation."

### Why should you care?
Because it's how you compose complex logic. You can use `$(...)` to calculate a filename or a value on the fly and pass it to another tool.

### Performance implications
Every time you use `$(...)` or `(...)`, Bash has to "fork" a new process. If you do this 10,000 times in a loop, your script will be very slow. Try to use Bash built-ins for simple string manipulation instead.

### Scope implications
Variables defined inside a subshell are lost when the subshell finishes. 
```bash
count=0
( count=5 )
echo $count # Still prints 0
```
This is a common source of confusion for beginners.

### When this is a bad idea
Don't use command substitution to read the content of a file into a variable if the file is large. `content=$(cat bigfile.txt)` will eat up your memory and likely crash the shell. Process the file line-by-line instead.
