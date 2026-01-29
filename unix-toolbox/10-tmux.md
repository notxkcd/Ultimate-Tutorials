# PHASE 10 — tmux (Terminal Multiplexing, Lightly)

Most people overcomplicate `tmux`. They think they need complex "dotfiles" and a dozen plugins. They don't. You need it for two things: **Persistance** and **Organization**.

### Why tmux exists
If you're connected to a server via SSH and your internet drops, your command dies. If you're inside `tmux`, the command keeps running. You can reconnect and pick up exactly where you left off.

### Basic Usage Only
- `tmux`: Start a session.
- `Ctrl+b d`: **D**etach (leave it running in the background).
- `tmux attach`: Get back into your last session.
- `Ctrl+b c`: **C**reate a new window.
- `Ctrl+b n/p`: **N**ext/**P**revious window.

### When tmux improves productivity
- You are running a long-running compile or backup.
- You want to keep your "editor" in one window and your "server logs" in another within the same terminal.
- You are working on a remote machine.

### When tmux is overkill
If you are just running one command on your local laptop, you probably don't need `tmux`. Just open another terminal tab. 

### Why people misuse this
They spend hours making `tmux` look like a desktop environment. It’s not a desktop environment. It’s a multiplexer. Keep it simple. Use it so your sessions don't die.

### Why this tool still matters in 2025
Because we live in a world of remote servers. Being able to "resume" your work exactly as you left it is the difference between a frustrating day and a productive one.
