# PHASE 12 — Portability

"My `sed` script works on Linux but breaks on my Mac." Welcome to Unix.

### The Two Worlds
- **GNU sed**: Found on Linux. Feature-rich, supports `-i` without an extension, and has many non-standard extensions.
- **BSD/POSIX sed**: Found on macOS, FreeBSD, and OpenBSD. Much stricter and more minimal.

### The "-i" Disaster
On GNU (Linux):
```bash
sed -i 's/a/b/' file
```
On BSD (macOS):
```bash
sed -i '' 's/a/b/' file # You MUST provide the empty string for the extension
```

### Why does this exist?
It exists because the Unix wars of the 80s and 90s led to different branches of the same tools. GNU re-implemented everything to be "better," while BSD stayed closer to the original Unix standards.

### Why should you care?
Because if you write a script for your company, and some people use Linux while others use macOS, your `sed` commands **will** break unless you are very careful.

### Why scripts break across systems
It’s usually the little things:
- GNU supports `\s` for space; BSD doesn't.
- GNU supports `\+` for "one or more"; BSD might not (without `-E`).
- Different handling of newlines in the replacement string.

### My Advice for Portability
1. **Always use -E.** Most modern `sed` versions support it.
2. **If you use -i, provide a backup extension** (like `-i.bak`). It works more consistently across platforms than trying to do it without an extension.
3. **Avoid GNU-specific escapes** like `\s` or `\w`. Use `[[:space:]]` instead.

### When this is a bad idea
Don't try to write a "universal" `sed` script that handles every possible edge case of every possible OS. If portability is that critical, use `perl` or `awk`. They are much more consistent across different operating systems.
