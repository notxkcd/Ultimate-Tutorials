# PHASE 5 — Actions

The action is what you do once a pattern matches. It’s a block of code enclosed in `{}`.

### Printing
The most basic action.
```awk
{ print $1, $3 }
```
Note the comma: it inserts the `OFS` (default space) between the values. If you omit the comma, AWK concatenates them.

### Formatting: `printf`
If you need precision, use `printf` (borrowed from C).
```awk
{ printf "Name: %-10s | Value: %d\n", $1, $2 }
```

### Multiple Statements
You can put multiple statements in one action, separated by semicolons or newlines.
```awk
{
    count++
    sum += $3
    print "Current average:", sum / count
}
```

### Why does this exist?
It exists because identifying data is only half the battle. You have to transform it into something useful.

### Why is it done this way?
Actions are enclosed in braces to clearly separate them from the patterns. It's a syntactic boundary.

### Why should you care?
Because the action is where you turn raw data into information.

### Why AWK mixes data and logic
In AWK, the data (fields) and the logic (arithmetic/string manipulation) live in the same space. There is no "data access layer." You just use `$1`. This minimizes the distance between the data and the solution.

### When this is a bad idea
Don't put massive amounts of procedural logic inside an action if it could be expressed as multiple rules. If your action block is 20 lines long, you’re likely writing "C in AWK," which is a sign you’re missing the point of the language.
