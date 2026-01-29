# PHASE 4 — Patterns

Patterns are the "scouts" of your AWK program. They tell AWK *which* lines to operate on. If you don't provide a pattern, the action runs on every line.

### Regular Expressions
The most common pattern. Put your regex between slashes:
```awk
/ERROR/ { print "Found an error!" }
```
You can match against specific fields using `~`:
```awk
$1 ~ /^user/ { print "Found a user line" }
```

### Relational Expressions
Standard comparisons: `==`, `!=`, `<`, `>`, `<=`, `>=`.
```awk
$3 > 100 { print $1, "exceeded the limit" }
```

### Range Patterns
Matches from the first pattern to the second pattern.
```awk
/START/, /END/ { print $0 }
```
This is useful for extracting blocks of text from logs.

### BEGIN and END
Special patterns that don't match input lines:
- **BEGIN**: Runs **once** before any lines are read. Use it for setup (e.g., setting `FS`).
- **END**: Runs **once** after all lines have been processed. Use it for summaries.

```awk
BEGIN { print "Processing Report..." }
{ count++ }
END { print "Total lines processed:", count }
```

### Why does this exist?
It exists to keep your logic clean. Instead of one giant function with 20 `if` statements, you have 20 independent rules.

### Why is it done this way?
It’s done this way to allow for "pattern-driven" processing. AWK is essentially a finite state machine for text.

### Why should you care?
Because it lets you write extremely descriptive code. `NR == 1 { print "Header:", $0 }` is much clearer than a procedural check inside a loop.

### Why BEGIN/END exist
They provide a lifecycle for your program. Without them, you couldn't initialize variables or print final totals.

### When this is a bad idea
Don't use range patterns if you can't guarantee that the "END" pattern will always appear after the "START" pattern. If the "END" is missing, AWK will match everything until the end of the file.
