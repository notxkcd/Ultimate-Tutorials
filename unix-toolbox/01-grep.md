# PHASE 1 — grep (Text Searching, Done Right)

`grep` stands for **G**lobal **R**egular **E**xpression **P**rint. It is the scout of the Unix world. Its only job is to look through text and find lines that match a pattern.

### Basic Usage
```bash
grep "pattern" file.txt
```

### Essential Flags
- `-i`: Ignore case (finds "Apple" and "apple").
- `-v`: Invert match (show lines that **do not** match).
- `-r`: Recursive (search every file in every subdirectory).
- `-l`: List files (only show the names of files that match, not the lines).
- `-C 3`: Context (show 3 lines before and after the match).

### Regular Expressions
Grep is the reason regex is a standard. Even a basic pattern like `^` (start of line) or `$` (end of line) gives you massive power.
```bash
grep "^# " config.txt  # Find only top-level comments
```

### Why does this exist?
It exists because files are big and human eyes are slow. You don't "look" for a setting in a 2,000-line config file; you `grep` it.

### Why is it done this way?
It's done this way to be a filter. Because `grep` outputs lines, you can pipe those lines into another tool. 

### Why should you care?
Because "find in files" is the most frequent operation in any technical work. If you're using a GUI search that takes 10 seconds to index, you're losing.

### Why people misuse this
People often `cat file | grep pattern`. This is the "Useless Use of Cat." Just do `grep pattern file`. It's shorter and faster.

### When this is a bad idea
Don't use `grep` to parse structured data like JSON or HTML. It's a line-oriented tool. If a value spans multiple lines, `grep` will miss the connection. For that, you need `jq` or a real parser.

### Why this tool beats reinventing the wheel
Every "modern" text search feature in every IDE is just a slower, more bloated wrapper around the logic of `grep`. Learn the original, and you're fast everywhere.
