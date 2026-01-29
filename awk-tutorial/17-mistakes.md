# PHASE 17 — Common AWK Mistakes

AWK is a sharp tool. If you don't know where the edge is, you'll cut yourself.

### 1. Trying to write programs instead of filters
AWK is a stream processor. If you're trying to build a complex interactive application with it, you're using the wrong tool. Use Python or Go.

### 2. Overcomplicated scripts
If your AWK script has multiple levels of nested `if` and `for` loops, you're missing the "Pattern -> Action" model. Try to break your logic into independent rules.

### 3. Regex Abuse
Writing a regex like `/[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*/` to match an IP address is ugly and hard to read. Use `/[0-9]+(\.[0-9]+){3}/` or, even better, just check if the field has 4 parts separated by dots.

### 4. Forgetting the defaults
Writing `{ print $0 }` is redundant. Just writing `{ print }` or even just a pattern that evaluates to true (like `1`) will do the same thing.

### 5. Ignoring Field Separators
Fighting with `$1` and `$2` because your file is comma-separated but you forgot to set `FS=","`.

### Why does this exist?
These mistakes happen because people come to AWK with baggage from other languages. They want it to be Java. It’s not Java.

### Why should you care?
Avoiding these mistakes makes your code "idiomatic." Idiomatic AWK is shorter, faster, and easier for the next person to read.

### When this is a bad idea
Don't be "too clever." The `!seen[$0]++` trick is great, but if your script is full of "code golf" tricks that no one else understands, you've created a maintenance nightmare.
