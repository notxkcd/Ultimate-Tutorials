# PHASE 3 — find (The File System Scalpel)

`find` is a tool that people love to hate because its syntax is "weird." But it's weird for a reason: it's not just a search tool; it's a query engine for your filesystem.

### Basic Usage
```bash
find . -name "*.txt"
```
`.` (where to start), `-name` (what to look for).

### Searching by Attribute
- `-type d`: Find only directories.
- `-type f`: Find only files.
- `-size +100M`: Find files larger than 100MB.
- `-mtime -7`: Find files modified in the last 7 days.

### Executing Commands Safely
The real power is the `-exec` flag:
```bash
find . -name "*.log" -exec rm {} +
```
`{}` is a placeholder for the file found. `+` means "run the command once for all files found" (faster than `;` which runs it once per file).

### Why does this exist?
It exists because directories are a tree, and sometimes you need to prune that tree based on more than just a name. You might need to "find all empty directories older than a month and delete them."

### Why is it done this way?
The syntax is `find [where] [criteria] [action]`. It’s built like a sentence. It’s verbose because it’s doing dangerous work. 

### Why find syntax scares people
Because it doesn't follow the "standard" Unix flag format (`--flag`). It uses `-word`. It feels like an alien language. But once you learn the vocabulary, it's incredibly precise.

### Why it’s worth learning anyway
Because you can automate filesystem maintenance in one line. No clicking through folders, no manual sorting.

### Common Catastrophic Mistakes
**Testing without -exec first.**
If you run `find . -name "*" -exec rm {} +` before checking what it found, you are going to have a very bad day. **Always** run the `find` command without the `-exec` part first to see the list of files it targets.

### Why this tool still matters in 2025
Cloud environments and servers have millions of files. You cannot manage them with a file manager. You manage them with `find`.
