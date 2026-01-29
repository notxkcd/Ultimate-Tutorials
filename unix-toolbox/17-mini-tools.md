# PHASE 17 — Little Known but Deadly Useful Tools

These are the "one-hit wonders" of Unix. They do one tiny thing, but when you need them, they save you an hour of coding.

### column (The Formatter)
Takes messy, space-separated text and turns it into a clean table.
```bash
cat data.txt | column -t
```

### sponge (The Write-back)
A standard pipe `grep "pattern" file > file` will empty the file because the redirect happens before the read. `sponge` (from `moreutils`) waits for the input to finish before writing.
```bash
grep "pattern" file | sponge file
```

### shuf (The Randomizer)
Shuffles lines. Great for picking a random item from a list.
```bash
ls *.jpg | shuf -n 1 | xargs feh
```

### tac (Reverse cat)
Prints lines in reverse order (bottom to top).

### nl (Number Lines)
Like `cat -n`, but with more control over formatting.

### yes (The Automator)
Outputs a string (default "y") forever. Pipe it into a command that asks for confirmation.
```bash
yes | rm -i *.txt
```

### timeout (The Terminator)
Runs a command but kills it if it takes too long.
```bash
timeout 10s ./slow_script.sh
```

### basename / dirname (The Path Splitters)
- `basename /etc/nginx/nginx.conf` -> `nginx.conf`
- `dirname /etc/nginx/nginx.conf` -> `/etc/nginx`
Essential for shell scripts.

### Why these feel trivial
Because they do so little.

### Why they are not
Because they are the "connective tissue" of a great pipeline. Each one removes a small piece of friction. When you have 20 of these tools in your mental library, you stop writing scripts and start writing pipelines.
