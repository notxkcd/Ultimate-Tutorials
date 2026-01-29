# PHASE 11 — sed in Pipelines

The true power of `sed` isn't when it's used alone, but when it's part of a chain of tools. This is the Unix Philosophy: "Write programs that work together."

### Combining with grep
```bash
grep "error" syslog | sed 's/.*: //' | sort | uniq -c
```
1. `grep` finds the errors.
2. `sed` strips out the timestamp and prefix.
3. `sort` and `uniq` count the occurrences.

### Combining with awk
```bash
# Use awk for the math, sed for the formatting
awk '{sum += $1} END {print sum}' data | sed 's/^/Total: $/'
```

### Why does this exist?
It exists because no single tool can do everything perfectly. `sed` is a specialist. It’s the "scalpel" that cleans up the data so other tools can process it.

### Why should you care?
Because a long pipeline of small, understandable commands is much easier to debug than one giant, monolithic script. You can see the data transforming at every step.

### Why sed shines in pipelines
`sed` is fast and has zero startup overhead. It doesn't need to "parse" the whole file like a heavier language might. It just starts editing the moment the first byte hits its stdin.

### When sed simplifies everything
When you have a tool that produces "ugly" output (like `ps` or `netstat`) and you just want to clean it up before sending it to a report. A quick `sed 's/  */ /g'` (to collapse multiple spaces) is a classic pipeline move.

### When this is a bad idea
Don't build a pipeline that is 20 stages long. At some point, the overhead of forking all those processes becomes a bottleneck, and the logic becomes impossible to follow. If you have `grep | sed | sed | grep | awk | sed`, it's time to just write one `awk` or `perl` script.
