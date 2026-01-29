# PHASE 9 — Globbing & Filename Expansion

Globbing is how the shell finds files. It is often confused with regular expressions, but it is much simpler and behaves differently.

### The Wildcards
- `*` : Matches any number of characters (including zero).
- `?` : Matches exactly one character.
- `[abc]` : Matches any one of the characters inside the brackets.
- `[a-z]` : Matches any character in the range.

### Example
```bash
ls *.jpg      # All jpg files
ls image?.png # image1.png, imageA.png, etc.
ls [0-9]*.txt # Any text file starting with a number
```

### Why does this exist?
It exists to save you from typing. You don't want to type `rm file1.tmp file2.tmp file3.tmp`; you want to type `rm *.tmp`.

### Why is it done this way?
It's a "shell expansion." Before the `rm` command even starts, the shell replaces `*.tmp` with the actual list of files. The program (`rm`) never even sees the `*`.

### Why should you care?
Because globbing is the fastest way to act on groups of files. If you understand globbing, you can move, delete, or process thousands of files in a single command.

### Why globbing is not regex
Regex is for matching patterns **inside** text. Globbing is for matching **filenames** on a disk. They use the same characters (`*`, `?`) but they mean different things. In regex, `*` means "zero or more of the previous character." In globbing, it just means "anything."

### Common disasters
The "Hidden File" trap. `rm *` does not delete files starting with a dot (`.bashrc`, etc.). If you try to delete everything with `rm .*`, you might accidentally match `..` (the parent directory) and delete everything in your system. **Be extremely careful with `.*`.**

### When this is a bad idea
Don't use globbing if you have millions of files in one directory. The shell will try to expand the list, hit the argument length limit, and crash. In those cases, use `find`.
