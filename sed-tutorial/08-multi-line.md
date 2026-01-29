# PHASE 8 — Multi-line Editing

By default, `sed` is a "one-line-at-a-time" editor. But sometimes the data you want to edit spans multiple lines.

### The Commands
- `N`: **N**ext. Read the next line of input and **append** it to the current pattern space (separated by a newline `\n`).
- `D`: **D**elete. Delete the first part of the pattern space (up to the first newline) and start the cycle again.
- `P`: **P**rint. Print the first part of the pattern space (up to the first newline).

### Example: Joining Lines
If you have a file where some lines are split and you want to join them:
```bash
# Before:
# Part 1
# Part 2
sed 'N;s/\n/ /' file
# After:
# Part 1 Part 2
```

### Why does this exist?
It exists because real-world data is messy. Headers might be on one line and values on the next. You need a way to bring them into the same "workspace" (the pattern space).

### Why is it done this way?
It allows `sed` to maintain its "stream" nature while still handling multi-line blocks. It just makes the pattern space bigger.

### Why should you care?
Because "joining lines" or "replacing a string that contains a newline" is a very common task. Without `N`, it’s impossible in `sed`.

### Why multi-line sed is dangerous
When you use `N`, you are taking control of the line-reading cycle. If you aren't careful, you can skip lines or create an infinite loop. It makes the "conveyor belt" much more complex.

### When this is justified
It’s justified for simple tasks like joining two lines or searching for a pattern that you know is split across a specific boundary. If you find yourself trying to process an entire multi-line XML tag in `sed`, you've gone too far. Use a tool that understands the structure.
