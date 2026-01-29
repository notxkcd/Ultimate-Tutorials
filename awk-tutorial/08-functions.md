# PHASE 8 — Functions

AWK comes with a toolbox of built-in functions, and it lets you build your own.

### Built-in Functions
- **String**: `length()`, `index()`, `substr()`, `split()`, `toupper()`, `tolower()`.
- **Numeric**: `int()`, `sqrt()`, `rand()`, `sin()`.
- **I/O**: `getline`, `system()`, `close()`.

### User-defined Functions
Syntax:
```awk
function name(parameter_list) {
    statements
    return value
}
```

### Scope and Variables
This is the only tricky part. **All variables in AWK are global.** 
To create a "local" variable, you must pass it as an extra parameter in the function definition (usually with a lot of spaces before it to show it's local).

```awk
function my_func(arg1,    local1) {
    local1 = arg1 * 2
    return local1
}
```

### Why does this exist?
It exists to allow code reuse. If you have a complex calculation or a custom string transformation, you shouldn't repeat it 5 times in your script.

### Why is it done this way?
The "local variables as parameters" hack is a relic of AWK’s simplicity. It avoids adding a `local` or `var` keyword to the language.

### Why should you care?
Because functions keep your script readable. If an action block is getting too complex, move the logic into a function with a descriptive name.

### Why AWK functions feel limited
They aren't "first-class." You can't pass functions to other functions. You don't have closures. AWK is a processing language, not a functional programming laboratory.

### When this is a bad idea
Don't use `getline` inside a function unless you really know what you're doing. It changes the state of the input stream, which can lead to bizarre bugs that are hard to track down.
