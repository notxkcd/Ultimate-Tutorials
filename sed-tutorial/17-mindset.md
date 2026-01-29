# PHASE 17 — Expert sed Mindset

You’ve reached the end. You aren't a `sed` master yet—that takes practice—but you have the right foundation. Here is how an expert thinks about the tool.

### Writing Readable sed
1. **Always use -E.**
2. **Use different delimiters** to avoid the "leaning toothpick" effect (`\/usr\/bin`).
3. **Comment your scripts.** If you put a `sed` command in a shell script, add a comment above it explaining what it does.
4. **Break it up.** Instead of one long `sed` string, use multiple `-e` flags or a script file.

### Knowing when NOT to use sed
This is the most important part of the mindset. An expert knows that `sed` is a scalpel, not a Swiss Army knife. 
- If you need to sum columns: `awk`.
- If you need to parse JSON: `jq`.
- If you need to edit a file interactively: `vim`.
- If you need to do complex logic: `python` or `go`.

### Respecting the Danger
An expert never runs `sed -i` on a file they haven't backed up or tested. They are paranoid. They know that a single typo in a `sed` command can be a very long day at the office.

### Why does this exist?
The expert mindset exists to balance the power of the tool with the safety of the system. 

### Why should you care?
Because "Senior Engineers" aren't the ones who know the most commands; they are the ones who know how to use the simplest commands safely and effectively.

### Final Lesson
`sed` is a tool for the patient and the precise. It rewards clarity and punishes cleverness. Use it with respect, and it will serve you for your entire career.

Go forth and edit some streams.
