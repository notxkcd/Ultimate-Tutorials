# PHASE 10 — Regular Expressions (Deep)

Regex isn't just a pattern in AWK; it's a first-class citizen used for matching and substitution.

### Regex in Patterns
We already saw `/pattern/`. But you can also use `~` and `!~`.
```awk
$1 ~ /^[0-9]+$/ { print "First field is a number" }
```

### Substitution: `sub` and `gsub`
- `sub(regex, replacement, target)`: Replaces the **first** occurrence.
- `gsub(regex, replacement, target)`: Replaces **all** occurrences (Global SUBstitute).

If you omit the target, it defaults to `$0`.
```awk
{ gsub(/ /, "_"); print } # Replace all spaces with underscores in the current line.
```

### Capture Groups
Basic AWK doesn't support capture groups in the way PCRE does, but `gawk` (GNU AWK) provides `match()` and the `BASH_REMATCH`-like `gensub()`. 

### Why does this exist?
Text is messy. Regex is the only way to find specific structures in unformatted strings.

### Why is it done this way?
Substitution functions return the **number of replacements made**. This is incredibly useful:
```awk
if (gsub(/ERROR/, "FAILURE") > 0) {
    print "Line was updated."
}
```

### Why should you care?
Because you can't process logs without regex. If you aren't comfortable with regex, you aren't comfortable with AWK.

### Why regex is core to AWK
AWK was built for "pattern matching." Regex is the most sophisticated form of pattern matching available.

### Common regex mistakes
- **Overmatching**: Using `.*` when you should be using `[^ ]*`. 
- **Escaping**: Forgetting that some characters (like `.` or `*`) have special meaning.
- **Complexity**: Writing a 100-character regex that no one can read. If your regex is that complex, try splitting the task into multiple AWK steps.
