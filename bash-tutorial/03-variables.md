# PHASE 3 — Variables & Expansion

Variables in Bash are simple, but the rules around them are where most scripts fail.

### Variables
You define a variable with `=`. **No spaces around the equals sign.**
```bash
name="Luke"
echo $name
```
To use a variable, you prefix it with `$`.

### Environment Variables
These are variables that are passed to every program the shell starts.
- `PATH`: Where the shell looks for programs.
- `HOME`: Your home directory.
- `USER`: Your username.

You can create one with `export`:
```bash
export EDITOR="vim"
```

### Quoting Rules (CRITICAL)
This is where 90% of Bash bugs are born.
1. **Single Quotes (`'...'`)**: Literal. Everything inside is treated exactly as it is.
   `echo '$USER'` prints `$USER`.
2. **Double Quotes (`"..."`)**: Interpreted. Variables and command substitutions are expanded.
   `echo "$USER"` prints `shahid`.

### Why does this exist?
Variables exist to save state and avoid repetition. Quoting exists because filenames can have spaces in them.

### Why is it done this way?
Bash is a shell, not a compiler. It treats everything as a string until it's told otherwise. Quoting is how you tell the shell, "This whole thing is one argument, even if it has spaces."

### Why should you care?
If you don't quote your variables, your script will break as soon as it hits a file named `My Vacation.jpg`. The shell will see two files: `My` and `Vacation.jpg`. 

### Why quoting is where bugs are born
Because it's easy to forget. **Rule of thumb: Always double quote your variables unless you have a specific reason not to.**

### Why this is dangerous
Unquoted variables can lead to command injection if the variable contains characters like `;` or `&`. 

### When this is a bad idea
Don't use variables for everything. If you find yourself using a variable for a command name, you might be over-engineering.
