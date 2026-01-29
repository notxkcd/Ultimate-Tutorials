# PHASE 7 — Control Flow

`sed` is technically Turing-complete. That means you can write any program in it, including loops and conditionals. It does this with "labels" and "branches."

### Labels
You define a label with a colon:
```sed
:mylabel
```

### Branching (b)
The `b` command is a "goto." It jumps to a label.
```sed
/pattern/b mylabel
```

### Conditional Branching (t)
The `t` command is "test." It jumps to a label **only if** the last `s///` command actually made a substitution.
```sed
s/find/replace/
t success
# ... logic for failure ...
:success
# ... logic for success ...
```

### Why does this exist?
It exists because simple "top-to-bottom" execution isn't enough for complex text processing. Sometimes you need to repeat a command until no more changes are found.

### Why is it done this way?
It’s "Assembly-style" programming. It’s low-level, primitive, and fast.

### Why should you care?
You care if you need to do something like "keep deleting spaces until there's only one left." A loop in `sed` is the most efficient way to do that.

### Why sed has a weird "goto"
Labels and branches were the standard way to handle control flow in early low-level languages. `sed` never evolved past that.

### Why this is painful
GOTO is famously "considered harmful." It makes code hard to follow (spaghetti code). In `sed`, where you already have a weird mental model of buffers, adding GOTOs makes it even worse.

### When this is a bad idea
If you are writing a "program" in `sed` that has multiple labels and complex branching, you are wasting your time. Write it in a real language. `sed` is for stream editing, not for building applications.
