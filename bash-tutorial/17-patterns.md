# PHASE 17 — Real-World Bash Patterns

You've learned the pieces. Here is how they look when they are put together in the real world.

### 1. The Backup Script
A classic task for Bash.
```bash
#!/bin/bash
set -euo pipefail

BACKUP_DIR="/mnt/backups/$(date +%Y-%m-%d)"
SOURCE_DIR="/home/luke/documents"

mkdir -p "$BACKUP_DIR"
tar -czf "$BACKUP_DIR/docs.tar.gz" "$SOURCE_DIR"

echo "Backup complete: $BACKUP_DIR"
```

### 2. The Service Checker
Keeping a system alive.
```bash
#!/bin/bash
SERVICE="nginx"

if ! systemctl is-active --quiet "$SERVICE"; then
    echo "$(date): $SERVICE is down! Restarting..."
    systemctl restart "$SERVICE"
fi
```

### 3. The Log Parser
Finding the "bad guys."
```bash
#!/bin/bash
# Find top 10 IPs trying to SSH into the box
grep "Failed password" /var/log/auth.log | awk '{print $(NF-3)}' | sort | uniq -c | sort -rn | head -n 10
```

### 4. Dotfiles Management
Automating your environment setup.
```bash
#!/bin/bash
# Link my config files to the home directory
files="bashrc vimrc tmux.conf"
for file in $files; do
    ln -sf "$(pwd)/$file" "$HOME/.$file"
done
```

### Why does this exist?
Because "Manual Work" is the enemy of productivity. These scripts are the "set and forget" tools that let you sleep at night.

### Why should you care?
Because these patterns cover 80% of what a sysadmin or a developer needs Bash for. You don't need to be a "wizard"; you just need to know how to combine `date`, `mkdir`, `tar`, and `grep`.

### Why Bash is still everywhere
Because it's the "lingua franca" of the data center. Whether you're in AWS, on a bare-metal server, or on a Raspberry Pi, these scripts will work. 

### Why this tool beats reinventing the wheel
You could write these in Python, but you'd be importing `subprocess`, `os`, `datetime`, and `shutil`. In Bash, these are all first-class citizens.
