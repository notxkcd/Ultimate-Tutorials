# PHASE 4 — Running Scripts

A script is just a text file with a list of commands. But to make it work correctly, you need to follow the Unix conventions.

### The Shebang (`#!`)
The first line of your script tells the kernel which interpreter to use.
```bash
#!/bin/bash
```
Or, for better portability:
```bash
#!/usr/bin/env bash
```

### Permissions
By default, a new file is not executable. You have to change its permissions.
```bash
chmod +x my_script.sh
```

### The PATH
When you type `ls`, the shell looks through the directories in your `$PATH` to find the `ls` binary. If you want to run a script in the current directory, you usually have to use `./my_script.sh`.

### Why does this exist?
The shebang exists so you can run a Bash script, a Python script, or a Ruby script the exact same way—by just calling the file. The system figures out the rest.

### Why is it done this way?
It's part of the "everything is a file" philosophy. The kernel reads the first few bytes of the file (the "magic number"), sees the `#!`, and knows what to do.

### Why scripts fail mysteriously
Usually because of the environment. A script might work when you run it in your terminal but fail when it's run by `cron` because `cron` has a very minimal `$PATH`. **Always use absolute paths in scripts if you can.**

### Portability concerns
Different systems have Bash in different places (`/bin/bash` vs `/usr/local/bin/bash`). Using `#!/usr/bin/env bash` is the "modern" way to solve this.

### Why people get this wrong
They forget to set the executable bit (`chmod +x`) and then wonder why they get "Permission denied." Or they name their script `test` and wonder why it doesn't work (because there is a built-in command called `test`).
