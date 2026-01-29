# PHASE 0 — Orientation (Why sed Exists)

You are probably here because you saw some unreadable incantation on StackOverflow and want to know why it works. Or maybe you're tired of opening `vim` just to change one word in a config file.

`sed` is the **Stream Editor**. It was written in the early 70s for a world where computer memory was expensive and files were processed line-by-line from tape. It is a fossil, but it is a fossil that can move a mountain of text while your modern IDE is still loading its splash screen.

### What sed is
`sed` is a non-interactive text editor. You don't "open" a file in `sed`. You pour text through it. It reads a line, applies your commands, prints the result, and moves on.

### Why sed was created
Back in the day, you couldn't always load a 10MB file into memory to edit it. You needed a way to edit text as a "stream." If you have a log file that is 100GB, you can't open it in VS Code. But you can pipe it through `sed` and change every "ERROR" to "FAILURE" without your computer breaking a sweat.

### sed vs awk
- **awk**: A full programming language for processing data. If you need to sum columns or do logic, use `awk`.
- **sed**: A tool for editing text. If you need to find-and-replace, delete lines, or insert text, use `sed`.

### sed vs grep
- **grep**: Finds text.
- **sed**: Edits text. (Though `sed` can find text too, `grep` is usually faster for just searching).

### Why does this exist?
It exists because text is the universal interface. Most of your system configuration is just text. `sed` gives you a way to automate the editing of that configuration.

### Why is it done this way?
It is done this way to be fast and memory-efficient. It doesn't care how big the file is; it only ever looks at one line at a time.

### Why should you care?
You should care because `sed` is a fundamental Unix tool. It is on your laptop, your server, and probably your router. Knowing `sed` means you can write scripts that "fix" systems automatically.

### When sed is the right tool
- Find and replace across one or many files.
- Deleting specific lines from a file.
- Extracting ranges of text.
- Quick edits in a pipeline.

### When sed is a mistake
- **Complex logic**: If you're using `sed` to do math, stop. Use `awk` or `python`.
- **Readability**: If your `sed` script is 50 characters of symbols, no one (including you) will be able to maintain it.
- **Structured data**: Don't use `sed` to parse JSON or XML. You will fail. Use `jq` or `xmlstarlet`.
