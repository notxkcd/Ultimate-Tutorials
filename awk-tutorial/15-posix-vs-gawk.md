# PHASE 15 — POSIX awk vs gawk

Not all AWKs are created equal. Depending on your OS, you might be using a different version.

### Versions
- **nawk**: "New" AWK (the 1985 version).
- **mawk**: An extremely fast version focused on performance.
- **gawk**: GNU AWK. The most feature-rich version.

### gawk Extensions
GNU AWK includes things that aren't in the POSIX standard:
- `asort()`: For sorting arrays.
- `gensub()`: Advanced capture group substitutions.
- Network sockets: Yes, `gawk` can talk to the internet.
- `strftime()`: Date and time formatting.

### Portability Concerns
If you write a script using `gawk` extensions, it will fail on a BSD system (like macOS) which might only have `nawk`.

### Why does this exist?
It exists because of the "GNU" philosophy of extending tools to be more useful, even if it breaks strict POSIX compliance.

### Why is it done this way?
GNU developers wanted AWK to be a more complete programming language. POSIX developers wanted it to be a stable, minimal standard.

### Why should you care?
Because your one-liner might work on your Linux laptop but break on your production OpenBSD server. Always know your environment.

### Why GNU awk exists
It exists because people liked AWK so much they wanted to use it for things it wasn't originally designed for—like complex date manipulation and network scripting.

### When this is a bad idea
Don't use `gawk` extensions if you are writing a script that needs to be portable across many different Unix-like systems. Stick to the POSIX standard if you want your script to still work in 20 years on a machine you haven't seen yet.
