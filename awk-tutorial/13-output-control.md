# PHASE 13 — Output Control

In AWK, you aren't just limited to printing to the screen. You can control exactly where your data goes.

### print vs printf
- `print`: Appends `ORS` (newline) automatically. Use it for quick output.
- `printf`: Gives you character-level control. No automatic newlines.

### Redirection
You can redirect output **from inside AWK**.
```awk
$3 > 100 { print $0 > "expensive_items.txt" }
$3 <= 100 { print $0 > "cheap_items.txt" }
```
Note: You must put the filename in quotes.

### Piping to Shell Commands
You can also pipe output directly to another shell command from within AWK.
```awk
{ print $1 | "sort -r" }
```
This is extremely powerful for sorting results on the fly.

### Closing Files
If you open a lot of files or pipes, you must close them with `close(filename)`. AWK has a limit on the number of open file descriptors.

### Why does this exist?
It exists because sometimes one stream of output isn't enough. You might want to split a log file into 10 different files based on the status code.

### Why is it done this way?
It uses the same `>` syntax as the shell, making it intuitive for Unix users.

### Why should you care?
Because it lets you build complex data-splitting scripts in a few lines of code.

### When this is a bad idea
Don't forget to close your files if you're writing to many of them in a loop. If you run out of file descriptors, AWK will fail silently or throw an error depending on the version.
```awk
# BAD: If you have thousands of unique usernames
{ print $0 > $1 ".txt" }
```
If you do this, you **must** close the file: `{ print $0 > $1 ".txt"; close($1 ".txt") }`.
