# PHASE 14 — Performance & Limits

AWK is surprisingly fast, but it’s not magic. Understanding its limits is the difference between a successful script and a hung process.

### Streaming Behavior
AWK is a "one-pass" processor. It reads a line, processes it, and moves on. This means its memory usage is constant *unless you use arrays*.

### Memory Usage
If you store everything in an associative array, you will eventually hit a wall.
```awk
# DANGEROUS on 100GB logs
{ lines[NR] = $0 }
```
AWK will try to store all 100GB in your RAM. Don't do this.

### When AWK becomes slow
- **Regex complexity**: A catastrophic backtracking regex will kill performance.
- **Array lookups**: While fast (O(1) average), millions of lookups add up.
- **Subshells**: Using `system()` or piping to shell commands inside a loop is very slow because it forks a new process every time.

### When to switch tools
- If you need to perform complex matrix math: Use **R** or **NumPy**.
- If you need to handle complex nested objects (JSON/XML): Use **jq** or **xmlstarlet**.
- If your script is over 200 lines: Use **Perl** or **Python**.

### Why does this exist?
It exists because AWK was designed for the hardware of the late 70s. It is optimized to be lightweight.

### Why should you care?
Because you don't want to be the guy who crashes a production server because you tried to load a 20GB log into an AWK array.

### Why AWK is fast
It's fast because it does less. It doesn't have a massive object-oriented runtime. It’s a lean machine for string and number manipulation.

### When this is a bad idea
Don't use AWK for heavy numerical simulations. While it has a `sqrt()` and `sin()`, it's an interpreted language and will be orders of magnitude slower than C or Fortran.
