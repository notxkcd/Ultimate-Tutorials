# PHASE 12 — Input Sources

AWK is a stream processor. It can drink from any tap you provide.

### Files
The most common way:
```bash
awk '{print}' file1.txt file2.txt
```
AWK will process `file1.txt` and then `file2.txt` as one continuous stream.

### stdin
If you don't provide a filename, AWK reads from standard input.
```bash
cat data.txt | awk '{print}'
```

### Piped Input
This is the power of the pipeline. AWK doesn't care where the text comes from.
```bash
grep "error" syslog | awk '{print $1, $2, $3}'
```

### Multiple Files: `ARGV` and `FILENAME`
You can detect which file you're currently in.
```awk
# Print the filename only on the first line of each file
FNR == 1 { print "Processing:", FILENAME }
```

### Why does this exist?
It exists because text is everywhere. By treating everything as a stream, AWK can be used for local files, network streams, or the output of other tools.

### Why is it done this way?
It’s done this way to follow the Unix philosophy: "Everything is a file (or a stream of bytes)."

### Why should you care?
Because you can build complex systems by piping small tools together. AWK is often the middle-man that reformats the output of tool A so tool B can understand it.

### Why AWK handles streams so well
AWK processes data "linearly." It doesn't need to see the end of the file to start working on the beginning. This means you can process files that are larger than your total RAM without any issues.

### When this is a bad idea
Don't use AWK to process data that isn't line-oriented unless you're prepared to manually redefine `RS` (Record Separator). If your data is a giant block of JSON with no newlines, AWK’s default behavior will treat it as one massive record, which might exceed its buffer limits.
