# PHASE 1 — The AWK Mental Model

Most people fail at AWK because they try to write it like C or Python. You have to unlearn that. AWK is not a list of instructions; it is a list of **rules**.

### Pattern → Action model
The core of AWK is simple:
```awk
pattern { action }
```
For every line of input, AWK checks if the `pattern` matches. If it does, it executes the `action`. That’s it.

- If you omit the `pattern`, the `action` runs for **every** line.
- If you omit the `action`, the default action is to **print** the line.

### Records and fields
AWK views the world in two dimensions:
1. **Records**: Usually lines. AWK processes one record at a time.
2. **Fields**: Usually words separated by whitespace. Inside an action, you access these as `$1`, `$2`, `$3`, etc. `$0` is the entire record.

### Why this model is powerful
It’s powerful because it removes the boilerplate. You don't have to open files, read lines, or split strings. AWK does all that work before your code even starts.

### Why is it done this way?
It’s done this way for speed and brevity. It’s a "stream-oriented" model. It doesn't load the whole file into memory; it just looks at what’s in front of it right now.

### Why should you care?
Once you understand this, you realize that most "data processing" is just identifying interesting lines (patterns) and doing something with them (actions).

### Why this looks strange to newcomers
Newcomers are used to "control flow" (if/then/else) being the skeleton of their program. In AWK, the *patterns* are the skeleton. The control flow is pushed to the outer layer of the language.

### Why people misuse this
People often write massive `if` statements inside a single `{ action }` block when they should have just written multiple `pattern { action }` rules. If you find yourself nesting `if` statements in AWK, stop. You're fighting the framework.
