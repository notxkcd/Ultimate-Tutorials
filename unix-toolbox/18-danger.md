# PHASE 18 — Dangerous Tools & Footguns

Unix assumes you know what you're doing. It will not stop you from destroying your system. Power requires restraint.

### rm (The Eraser)
There is no "Trash" in the shell. `rm` is forever.
- `rm -rf /`: The classic disaster. 
- `rm -rf .*`: This can be dangerous because `..` (the parent directory) is a hidden directory starting with a dot.

### dd (The Data Destroyer)
`dd` is used for low-level copying of bytes (like writing an ISO to a USB).
- `if`: Input File.
- `of`: Output File.
If you swap these, or point `of` at your hard drive instead of your USB, you lose everything.

### chmod / chown (The Permissions Trap)
If you `chmod -R 777 /`, you have effectively destroyed the security of your system. Many programs (like `ssh`) will refuse to run if their configuration files are too accessible.

### sudo (The Root of Evil)
`sudo` lets you run commands as the superuser. 
**Rule:** Only use `sudo` when you **must**. If a command works without it, run it without it. Don't get into the habit of typing `sudo` before every command just to avoid permission errors.

### Why power requires restraint
In Unix, the user is the master. The system will not second-guess you. If you tell it to delete itself, it will.

### How to be safe
1. **Always use -v (verbose)** when running dangerous commands. It shows you what is happening in real-time.
2. **Use ls before rm.** If you are going to run `rm *.tmp`, run `ls *.tmp` first to see exactly which files will be deleted.
3. **Double-check your paths.** A leading slash `/` changes everything.
4. **Be skeptical of copy-pasted commands.** Never run a `sudo` command from the internet unless you understand every single flag.
