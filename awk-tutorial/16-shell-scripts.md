# PHASE 16 — AWK in Shell Scripts

AWK is the secret sauce of a great shell script. It handles the "brain work" while the shell handles the "body work" (files, pipes, processes).

### Embedding AWK
You usually embed AWK inside a script using single quotes to prevent the shell from expanding `$1`, `$2`, etc.
```bash
#!/bin/bash
user=$1
awk -v u="$user" '$1 == u { print $3 }' /etc/passwd
```
Use the `-v` flag to pass shell variables into AWK safely. **Never** try to inject variables directly into the AWK string; it's a security risk and a quoting nightmare.

### Quoting Pitfalls
The shell and AWK both use `$`. This is the source of 99% of bugs.
- Inside `'...'`, the shell ignores `$`. AWK sees `$1`.
- Inside `"..."`, the shell tries to expand `$1` before AWK ever sees it.
**Rule of thumb**: Always use single quotes for the AWK program.

### Readability Tradeoffs
A 20-line shell script with 5 embedded AWK one-liners can be harder to read than one 25-line AWK script. If your shell script is doing nothing but piping into AWK, just write an AWK script.

### Why does this exist?
It exists because the shell is bad at math and string manipulation. AWK is good at both.

### Why should you care?
Because a well-placed AWK command can replace a complex loop of `read`, `grep`, and `sed`. It makes your shell scripts faster and shorter.

### When AWK improves scripts
When you need to perform logic on specific columns or maintain a running total. The shell’s `while read` loop is notoriously slow compared to AWK.

### When this is a bad idea
Don't use AWK for simple tasks that `grep` or `cut` can do. If you just need the first field of a space-separated file, `cut -d' ' -f1` is more idiomatic and often faster.
