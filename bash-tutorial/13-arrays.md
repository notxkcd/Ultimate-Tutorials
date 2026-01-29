# PHASE 13 — Arrays (Bash-Specific)

Bash is not a data-processing language, but sometimes you need more than just single strings. Bash provides two types of arrays: indexed and associative.

### Indexed Arrays (Standard)
```bash
# Declaration
fruits=("apple" "banana" "cherry")

# Accessing (Note the braces!)
echo "${fruits[0]}"

# Adding an element
fruits+=("date")

# Getting all elements
echo "${fruits[@]}"

# Getting the number of elements
echo "${#fruits[@]}"
```

### Associative Arrays (Key-Value)
*Note: Requires Bash 4.0 or newer.*
```bash
declare -A user_ages
user_ages=( ["luke"]=30 ["bob"]=25 )

echo "${user_ages[luke]}"
```

### Why does this exist?
Arrays exist because some things are naturally groups. If you're processing a list of usernames or a list of files, an array is much cleaner than a long space-separated string.

### Why is it done this way?
The syntax `${fruits[0]}` is clunky because Bash uses `$fruits` to mean the first element. To disambiguate the index, you have to use the curly braces `{}`. It's an artifact of maintaining backward compatibility.

### Why should you care?
Because it prevents the "splitting bug." If you have a list of filenames with spaces, putting them in an array `${files[@]}` keeps them as individual items. A normal variable would split them into a mess.

### When arrays help
- Storing a list of arguments to pass to a command.
- Mapping keys to values (associative).
- Collecting the results of a loop.

### When they make things worse
Don't use arrays to store massive amounts of data. Bash arrays are memory-heavy and slow compared to any real language. If you need a hash map with 100,000 entries, use AWK or Python.

### Why people get this wrong
They forget the `{}` and write `$fruits[0]`. Bash will print the first element followed by the literal string `[0]`. It's one of the most common syntax errors in Bash.
