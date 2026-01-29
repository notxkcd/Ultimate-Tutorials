# PHASE 3 — Basic Commands

Most of what you do in `sed` involves four simple commands. Everything in `sed` is a single character. It is the peak of 1970s minimalism.

### `p` (Print)
Prints the current pattern space. Usually used with the `-n` flag (which suppresses default printing).
```bash
sed -n 'p' file # Prints every line (same as 'cat')
```

### `d` (Delete)
Deletes the current pattern space and immediately starts the next cycle (reads the next line).
```bash
sed '3d' file # Deletes line 3
```

### `s` (Substitute)
The workhorse. We will cover this in detail in Phase 4.
```bash
sed 's/apple/orange/' file
```

### `q` (Quit)
Stops `sed` immediately. This is great for performance on large files.
```bash
sed '10q' file # Prints the first 10 lines and then stops (same as 'head')
```

### Why sed commands are minimal
They are single letters because programmers used to have to type on clunky mechanical keyboards and every keystroke mattered.

### Why is it done this way?
The command structure is `[address]command`. If you don't provide an address, the command applies to every line. If you do (like `3d`), it only applies there.

### Why should you care?
Because these four characters cover 90% of your use cases. If you can delete a line, quit early, and substitute a word, you are already more productive than most.

### Why this is painful
Since everything is a single letter, `sed` scripts look like noise. `3d;10q;s/a/b/` is not exactly "readable." You have to learn the "alphabet" of `sed`.
