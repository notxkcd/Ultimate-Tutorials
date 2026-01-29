# PHASE 11 — Text Processing Patterns

There are certain tasks AWK was born to do. If you learn these "recipes," you can solve 90% of your data tasks.

### Counting
Count occurrences of a value.
```awk
{ count[$2]++ }
END { for (v in count) print v, count[v] }
```

### Summarizing (Sum / Average)
Calculate the total and average of a column.
```awk
{ sum += $3; count++ }
END { print "Total:", sum, "Average:", sum/count }
```

### Filtering Unique Values
Like `uniq`, but more powerful.
```awk
!seen[$0]++
```
(This is a classic AWK one-liner. The expression `!seen[$0]++` is true only the first time a line is seen. Since it has no action, it prints the line.)

### Aggregating (Group By)
Group data by a key.
```awk
{ totals[$1] += $2 }
END { for (k in totals) print k, totals[k] }
```

### Why does this exist?
Because these are the fundamental operations of data analysis. AWK makes them easier than SQL or Excel for text files.

### Why is it done this way?
It’s done this way to be as short as possible. The `!seen[$0]++` trick is the pinnacle of AWK's "minimum characters, maximum leverage" philosophy.

### Why should you care?
Because these "idioms" are how you think in AWK. Once you stop thinking about "how to loop" and start thinking about "what to count," you've mastered the language.

### Why AWK replaces many scripts
Many people write Python scripts that are just 50 lines of boilerplate around these 5 core operations. AWK cuts the boilerplate and gives you the result directly.
