# PHASE 10 — Input & Output Control

By default, `sed` takes input from a file or stdin and prints everything to stdout. But you can be much more selective.

### Suppressing Output (-n)
The `-n` flag tells `sed` to **not** print the pattern space at the end of each cycle. You then use the `p` command to print only what you want.
```bash
sed -n '/IMPORTANT/p' file # Only print lines with "IMPORTANT" (same as grep)
```

### Reading Files (r)
You can insert the contents of another file into the stream.
```bash
sed '/INCLUDE/r otherfile.txt' file
```
When `sed` hits a line matching "INCLUDE", it dumps the entire contents of `otherfile.txt` right after it.

### Writing Files (w)
You can send specific lines to a different file.
```bash
sed '/ERROR/w errors.log' main.log
```
This prints everything to the screen (standard behavior) but **also** writes the error lines to `errors.log`.

### Why does this exist?
It exists because `sed` is a "Stream Editor," and sometimes you want to split or join streams. You might want to generate a report while also filtering the main data.

### Why is it done this way?
It allows `sed` to act as a "router" for text. It can take one input and produce multiple outputs simultaneously.

### Why should you care?
Because it lets you automate complex file manipulations. For example, you can "inject" a standard license header into 100 source files using the `r` command.

### When this is a bad idea
Don't use the `w` command inside a complex loop if you are writing to thousands of different files. `sed` might hit the operating system's limit for open file descriptors. For massive splitting tasks, `awk` is usually better.
