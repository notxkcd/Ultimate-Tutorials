# PHASE 7 — Control Flow

While AWK is pattern-driven, you sometimes need traditional control flow *inside* your actions.

### if / else
Exactly like C.
```awk
{
    if ($3 > 100) {
        print "High"
    } else {
        print "Low"
    }
}
```

### Loops: while and for
```awk
# while
{
    i = 1
    while (i <= NF) {
        print "Field", i, "is", $i
        i++
    }
}

# for (C-style)
{
    for (i = 1; i <= NF; i++) {
        print "Field", i, "is", $i
    }
}
```

### break / continue
Standard usage: `break` exits the loop, `continue` skips to the next iteration.

### next
Special AWK keyword: `next` stops processing the **current line** and moves to the **next line** of input, starting over from the first rule.

### Why does this exist?
It exists because some logic is too complex to be captured by patterns alone. Sometimes you need to iterate over fields or make fine-grained decisions.

### Why is it done this way?
Go check out C. AWK was written by the guys who wrote C. They kept it consistent.

### Why should you care?
Because it gives you the full power of a general-purpose language when you need it.

### Why AWK control flow is minimal
Because the *real* loop is the one AWK does for you over the input file. You shouldn't need a lot of loops inside your code if you're using AWK correctly.

### When this is a bad idea
If you find yourself writing a `while` loop that reads from another file, you're probably doing it wrong. AWK is a stream processor. If you're fighting the stream, you're using the wrong tool.
