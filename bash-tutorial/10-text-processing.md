# PHASE 10 — Text Processing (Bash as Glue)

Bash is mediocre at math and terrible at UI, but it is the world champion of text processing—not because of Bash itself, but because of the tools it calls.

### The Big Players
- **grep**: Finds lines.
- **sed**: Edits lines (stream editor).
- **awk**: Processes columns (the accountant).
- **cut**: Snips pieces of lines.
- **sort/uniq**: Organizes and deduplicates.

### Example: Finding the top 5 IP addresses in a log
```bash
cat access.log | cut -d' ' -f1 | sort | uniq -c | sort -rn | head -n 5
```
This is a pipeline. Each tool does one thing and passes it to the next.

### Why does this exist?
Because most data in Unix is text. Logs, configs, and system stats are all just lines of characters. If you can process text, you can control the system.

### Why should you care?
Because you can solve complex data problems without writing a "program." A 50-line Python script that parses a log file can usually be replaced by a 1-line Bash pipeline that is faster and easier to read.

### Why Bash shines here
Because of the pipe (`|`). Bash was built to facilitate the flow of data between tools. It doesn't try to be the tool; it's the manager of the tools.

### Why rewriting this in Python is often worse
Python is great, but for simple text munging, it's "heavy." You have to open files, handle line endings, import modules, and write loops. In Bash, the loop is implicit in the pipeline.

### When this is a bad idea
If your text processing requires "state" (e.g., "if I saw this on line 5, do this on line 10"), Bash pipelines get messy. That's when you move to a real AWK script or a Python script.
