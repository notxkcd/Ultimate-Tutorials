# PHASE 5 — Addressing

In `sed`, you don't always want to edit every line. Addressing is how you tell `sed` *where* to apply your commands.

### Line Numbers
Apply a command to a specific line:
```bash
sed '3s/old/new/' file # Only on line 3
```

### Regex Addresses
Apply a command only to lines that match a pattern:
```bash
sed '/ERROR/d' file # Delete lines containing "ERROR"
```

### Ranges
Apply a command to a block of text:
```bash
sed '1,5d' file       # Delete lines 1 through 5
sed '/START/,/END/d' file # Delete everything between START and END
```

### The "Not" operator (!)
Apply a command to everything **except** the address:
```bash
sed '/IMPORTANT/!d' file # Delete every line that does NOT contain "IMPORTANT"
```

### Why does this exist?
It exists because files have structure. You might only want to change a setting inside a specific `<VirtualHost>` block in an Apache config, not everywhere in the file.

### Why is it done this way?
It allows for "context-aware" editing. By combining a regex address with a command, you create a rule: "When you see this, do that."

### Why should you care?
Because addressing is what turns `sed` from a simple find-and-replace tool into an editor. You can target headers, footers, or specific data blocks with precision.

### Why this is painful
Range addresses (`/START/,/END/`) are "greedy" and stateful. If "END" is missing, `sed` will match everything until the end of the file. If there are multiple "START"s, things can get confusing quickly.

### When this is a bad idea
Don't use complex line number ranges for files that change frequently. If you delete "line 52" today, but someone adds a line at the top of the file tomorrow, your script will delete the wrong data. Use regex addresses instead; they are more robust.
