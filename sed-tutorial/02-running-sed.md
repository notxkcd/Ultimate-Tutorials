# PHASE 2 — Running sed

Using `sed` is simple, but there are a few flags you need to know to avoid destroying your data.

### The basic command
```bash
sed 'commands' filename
```
By default, `sed` prints the result to your terminal and **does not** change the original file.

### Multiple commands (-e)
If you want to do two things at once:
```bash
sed -e 's/a/b/' -e 's/c/d/' file
```

### Script files (-f)
If your `sed` program is long, put it in a file:
```bash
sed -f script.sed file
```

### Inline editing (-i)
This is the one everyone uses. It saves the changes back to the original file.
```bash
sed -i 's/old/new/' config.txt
```

### Why -i is dangerous
If you make a mistake in your regex, `sed -i` will happily overwrite your config file with garbage. 
**Pro-tip**: Always provide a backup extension:
```bash
sed -i.bak 's/old/new/' config.txt
```
This creates `config.txt.bak` before making changes.

### Why does this exist?
The `-i` flag was actually a later addition (it wasn't in the original `sed`). It exists because users got tired of doing `sed '...' file > tmp && mv tmp file`.

### Why is it done this way?
`sed` is built to be a filter in a pipeline. Its default behavior is to take input and spit it out to `stdout`.

### When this is a bad idea
Never use `sed -i` on a file if you aren't 100% sure your regex is correct. Test it without `-i` first. Once you see the output is correct, then commit the change.
