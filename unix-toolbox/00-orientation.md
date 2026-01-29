# PHASE 0 — Orientation (Unix as a Toolbox)

Most people use their computer like a consumer. They open an "app" to do a "task." If the app doesn't have a button for what they want, they're stuck. They go looking for another app.

The Unix way is different. You don't have "apps." You have **tools**.

### What Unix tools are
Unix tools are small, specialized programs that do one thing and do it perfectly. They don't have splash screens, they don't have telemetry, and they don't have bloated GUIs. They take text in, they spit text out.

### Why Unix favors many small programs
Because small programs are **composable**. If you have a tool that finds lines in a file (`grep`) and a tool that counts lines (`wc`), you don't need a third tool to "find and count." You just plug them together. 

### Pipelines as a way of thinking
The pipe operator `|` is the most powerful thing on your system. It lets you build a custom machine on the fly. 
- `tool_a | tool_b | tool_c`
Data flows through the pipeline like water through a factory. You are the architect of that factory.

### Why learning tools beats learning frameworks
Frameworks die. Every five years, some new "revolutionary" library comes along and makes the old one obsolete. But `grep` has been around since 1973. The time you spend learning these tools is an investment that will pay off for the rest of your life. 

### Why people underestimate the shell
People think the shell is "just for running commands." They think it's primitive. They're wrong. The shell is a high-level environment for orchestrating logic. It's the difference between being a factory worker and being the factory owner.

### Why this exists?
It exists because complexity is a trap. By keeping tools small and focused on text, Unix avoids the "bloat-cycle" that kills most software.

### Why should you care?
You should care because knowing these tools gives you **leverage**. You can solve in five seconds what would take a "modern" developer an hour of clicking through menus or writing a custom script.

---
We are going to go through these tools one by one. No fluff. Just leverage.
