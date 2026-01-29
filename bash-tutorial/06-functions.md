# PHASE 6 — Functions

Functions in Bash are not like functions in real programming languages. They are more like "internal scripts" or aliases with arguments.

### Defining functions
```bash
cleanup() {
    echo "Cleaning up..."
    rm -rf /tmp/myscript-*
}
```

### Arguments
Functions use the same argument variables as scripts: `$1`, `$2`, etc.
```bash
greet() {
    echo "Hello, $1"
}
greet "Luke"
```

### Scope
By default, all variables in Bash are **global**. If you change a variable inside a function, it changes for the whole script. 
**Use the `local` keyword.**
```bash
my_func() {
    local name="private"
    echo $name
}
```

### Return values
Functions in Bash do not "return" values like `return 5`. They only return an **exit code** (0-255). If you want to "return" a string, you `echo` it and capture it with command substitution.
```bash
get_name() {
    echo "Luke"
}
result=$(get_name)
```

### Why does this exist?
Functions exist to avoid repetition. If you have a piece of logic (like error logging) that you use 10 times, you put it in a function.

### Why is it done this way?
It keeps the mental model of the shell consistent. A function is just a command that happens to be defined inside your script instead of as a separate file.

### Why should you care?
Because it makes your scripts readable. Instead of a 200-line wall of text, you have a 10-line "main" part that calls descriptive functions like `check_dependencies`, `run_backup`, and `notify_user`.

### Why Bash functions are weird
The lack of a real return value is the biggest hurdle. You have to learn to think in terms of "output" and "exit status" rather than "returning a value."

### How to use them safely
- **Always use `local` for variables.**
- **Check the exit status of your functions.**
- **Don't over-complicate.** If a function is more than 20 lines, it might be a separate script.
