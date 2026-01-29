# PHASE 2 — Running AWK

AWK is designed to be used directly in the shell. It lives in the pipeline.

### The `awk` command
The basic syntax is:
```bash
awk 'program' input_file
```
Or as part of a pipe:
```bash
ls -l | awk '{print $9, $5}'
```

### One-liners
AWK’s strength is the one-liner. These are short programs you type directly into the terminal to get an immediate answer.
```bash
# Print the third column of a file
awk '{print $3}' file.txt

# Print lines longer than 80 characters
awk 'length($0) > 80' file.txt
```

### Script files
If your program is longer than a line, put it in a file (usually `.awk`).
```awk
# script.awk
$3 > 100 {
    print $1, "is expensive:", $3
}
```
Run it with `-f`:
```bash
awk -f script.awk data.txt
```

### Shebang usage
You can make your AWK scripts executable just like shell scripts.
```awk
#!/usr/bin/awk -f
{ print $1 }
```

### Why does this exist?
It exists to facilitate "exploratory programming." You don't "build" an AWK project. You run a command, see the result, and refine the command.

### Why is it done this way?
The `-f` flag exists so you can keep complex logic separate from the shell's quoting nightmares. Shell quoting is the #1 reason AWK one-liners fail.

### Why should you care?
Because once you have a library of small AWK scripts, you become a wizard. You can transform data between formats instantly.

### Why AWK excels at one-liners
AWK has a lot of "defaults" that just make sense. It assumes you want to split by whitespace. It assumes you want to print if you don't say otherwise. These defaults are what make one-liners possible.

### When this is a bad idea
Don't try to pass massive AWK programs as a single string to the `awk` command in a shell script. It becomes a quoting disaster that no human can read. If it's more than two lines, use a file.
