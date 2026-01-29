# PHASE 4 — Substitution (CORE sed)

If you know one thing about `sed`, it’s `s///`. This is the reason the tool still exists.

### The s/// command
```bash
sed 's/regex/replacement/flags'
```

### Delimiters
You don't have to use `/`. If you are editing file paths, `/` is annoying because you have to escape it (`\/`). You can use any character:
```bash
sed 's@/usr/bin@/usr/local/bin@' # Much cleaner
```

### Flags
- `g`: Global. Replace **all** occurrences on the line, not just the first one.
- `i`: Case-insensitive (GNU extension).
- `p`: Print the line only if the substitution happened.

### Examples
```bash
# Before: Hello world, world
sed 's/world/Gopher/' file
# After: Hello Gopher, world

# Before: Hello world, world
sed 's/world/Gopher/g' file
# After: Hello Gopher, Gopher
```

### Why does this exist?
It exists because "Find and Replace" is the most common text editing task in history.

### Why is it done this way?
The `s///` syntax was borrowed from `ed`, the original Unix line editor. It’s concise and powerful.

### Why should you care?
Because you can use this in your terminal right now to fix a typo in a file without leaving your shell.

### Why this is famous
It’s famous because it’s a "mini-language" for text transformation. With regex, you can do things like "swap the first two words of every line":
```bash
sed 's/\([^ ]*\) \([^ ]*\)/\2 \1/' file
```
(Don't worry about the backslashes yet; we'll get to that in Phase 9).

### When this is a bad idea
Don't use `sed` substitution for complex data structures where a value might span multiple lines. `sed` sees the world one line at a time. If your "target" is split across two lines, `s///` will miss it.
