# PHASE 6 — Variables

AWK has two types of variables: built-in and user-defined.

### Built-in Variables
You already know `NF` and `NR`. Others include:
- **FILENAME**: The name of the current input file.
- **FNR**: The record number in the **current** file (resets to 1 for each file).
- **ENVIRON**: An associative array containing your environment variables.

### User-defined Variables
You don't declare them. You just use them.
```awk
{ total += $3 }
```
Variables are global by default.

### Typing Rules
AWK is "loosely typed." A variable can be a string or a number depending on the context.
```awk
x = "10"
y = x + 5  # y is 15
z = x " pieces"  # z is "10 pieces"
```

### Initial Values
Uninitialized variables are `0` in a numeric context and `""` (empty string) in a string context.

### Why does this exist?
It exists to make the language "low friction." You don't want to spend three lines declaring a counter variable when you're writing a one-liner.

### Why is it done this way?
It’s done this way to allow for rapid prototyping. AWK assumes you know what you're doing with your variables.

### Why should you care?
Because variables allow you to maintain **state** across lines. This is what makes AWK a programming language and not just a filter.

### Why AWK is dynamically typed
Because text is ambiguous. "100" is a string and a number. AWK lets you treat it as either without forcing you to write `parseInt()` everywhere.

### When this is a bad idea
Dynamic typing can lead to "silent failures." If you have a typo in a variable name, AWK won't complain; it will just create a new variable initialized to `0`. 
```awk
{ count++ }
END { print cont } # Prints 0 because of the typo 'cont'
```
Be careful.
