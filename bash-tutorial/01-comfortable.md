# PHASE 1 — Getting Comfortable in the Shell

Before you write a script, you have to understand the environment. The shell is not just a place to launch programs; it is an interactive environment.

### What a shell does
The shell is a loop:
1. **Read**: It takes your input.
2. **Parse**: It breaks the input into a command and its arguments.
3. **Execute**: It finds the program and runs it.
4. **Repeat**: It waits for the next command.

### Running commands
Every command follows this structure: `command [flags] [arguments]`.
- `ls`: The command.
- `-l`: A flag (changes the behavior).
- `/home`: An argument (what the command acts on).

### Exit codes
This is the most important concept in shell scripting. Every single program you run returns a number when it finishes (0 to 255).
- **0**: Success.
- **Not 0**: Failure.

You can check the exit code of the last command with `echo $?`.

### Why does this exist?
It exists because programs need a way to tell the shell "I'm done, and here's how it went" without printing text that might be misinterpreted.

### Why is it done this way?
Numbers are easy for computers to check. If you're writing a script, you don't want to parse the word "Success" in five different languages. You just check if the number is 0.

### Why should you care?
Because your scripts will rely on these numbers. If a backup fails, the backup program returns a non-zero code. Your script sees that and stops before it deletes the old backup.

### Why everything returns a number
It's the lowest common denominator of communication. It's blunt, it's clear, and it's fast.

### When this is a bad idea
Don't assume every programmer follows the rules. Some poorly written tools return 0 even when they fail. Always test your tools before trusting their exit codes.
