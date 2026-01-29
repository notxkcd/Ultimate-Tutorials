# PHASE 9 — tree, du, ncdu (Filesystem Insight)

You are running out of disk space. Where did it go? You could click through every folder in a GUI, or you could use tools that actually show you the data.

### tree
Most people use `ls`. But `tree` shows you the hierarchy.
```bash
tree -L 2  # Show only 2 levels deep
```
It’s the best way to understand the structure of a new project.

### du (Disk Usage)
`du` shows you how much space files and directories take up.
```bash
du -sh *  # s: summary, h: human-readable
```
This tells you which folder in your current directory is the biggest.

### ncdu (NCurses Disk Usage)
`ncdu` is one of the few "modern" replacements I recommend. It's a terminal UI for `du`.
```bash
ncdu
```
It lets you navigate your disk with arrow keys and see which folders are the biggest. You can even delete things directly from the interface. It is infinitely faster than any GUI "Disk Utility."

### Why does this exist?
Because filesystems are massive. Guessing where the space went is a waste of time. These tools give you empirical data.

### Why should you care?
Because a full disk is a broken system. Being able to find and clear 10GB of cache in five seconds is a superpower.

### Why guessing is worse than measuring
People often delete small files they think are big while ignoring a 50GB log file they didn't know existed. Use `du` or `ncdu` to find the real culprit.

### When this is a bad idea
Don't run `du /` or `ncdu /` on a massive network drive or a slow hard drive unless you're prepared to wait. It has to visit every single file. For large disks, start in a specific directory you suspect is problematic.
