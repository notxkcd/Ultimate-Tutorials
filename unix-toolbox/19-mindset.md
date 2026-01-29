# PHASE 19 — The Unix Power User Mindset

You’ve seen the tools. But being a power user isn't about memorizing flags. It’s about a specific way of thinking.

### Thinking in Pipelines
When you have a problem, don't ask "what program does this?" Ask "how can I transform the data I have into the data I want?" 
Break the problem down into steps:
1. Find the lines (`grep`)
2. Extract the field (`awk` or `jq`)
3. Sort and count (`sort`, `uniq -c`)
4. Format the output (`column`)

### Writing Boring Shell One-liners
A "clever" script is a maintenance nightmare. A "boring" pipeline is easy to read, easy to debug, and fast to write. If you can't solve it in a one-liner, only then consider writing a script.

### Composing Tools instead of Scripting
Don't write a 50-line Python script to do something that `find | xargs` can do. Every line of code you write is a line of code you have to maintain. A pipeline of standard tools is maintained by the community.

### Knowing When to Stop
The shell is great for text processing and orchestration. It is **not** for:
- Heavy math.
- Complex data structures.
- Large-scale application logic.
If your shell script has functions, complex error handling, and nested loops, it’s time to move to a general-purpose language like Go or Python.

### Respecting the System
The Unix environment is your partner. Learn its conventions. Learn where files live (`/etc`, `/var`, `/tmp`). Respect the permissions. 

### Final Goal
You should now be able to navigate a Linux system with confidence, diagnose problems with empirical data, and automate repetitive tasks with simple, composable tools. 

Minimalism is not about having less; it's about having exactly what you need to be powerful.

Go forth and pipe.
