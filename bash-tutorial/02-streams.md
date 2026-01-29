# PHASE 2 — Files, Streams, and Pipes (CORE UNIX)

This is the heart of Unix. If you don't understand this, you are just typing in the dark.

### stdin / stdout / stderr
Every program starts with three "streams":
1. **stdin (0)**: Standard Input (where it reads data from).
2. **stdout (1)**: Standard Output (where it sends normal data).
3. **stderr (2)**: Standard Error (where it sends error messages).

By default, all of these are connected to your terminal.

### Redirection
You can move these streams around:
- `>` : Send stdout to a file (overwrites).
- `>>`: Send stdout to a file (appends).
- `2>`: Send stderr to a file.
- `<` : Read stdin from a file.

Example: `ls /root 2> error.log` (The error message goes to the file, not your screen).

### Pipes (`|`)
The pipe takes the **stdout** of the first command and connects it to the **stdin** of the second.
```bash
ls -l | grep ".txt" | wc -l
```
This is a factory line. You've just built a custom tool to count text files.

### Why does this exist?
It exists because of the "Small Tools" philosophy. If tools can talk to each other via text, you don't need "all-in-one" monsters. You build what you need.

### Why is it done this way?
Text is the universal interface. Every program understands text. By using streams, the operating system doesn't have to know anything about the data inside; it just moves the bytes.

### Why should you care?
Because this is where the power is. You can take the output of a web server log, filter it for errors, find the IP addresses, and block them in the firewall—all in one line.

### Why text streams won
They are easy to debug. You can see what's happening at every step of the pipe just by removing the later stages.

### Why this model is still unbeatable
It is infinitely scalable. Whether you are processing a 1KB file or a 10TB stream, the logic of the pipe remains the same. It is the peak of minimalist design.
