# PHASE 14 — cron, at (Time as a Tool)

Automation is the reason we use computers. If you're doing something manually every day, you're doing it wrong.

### cron (The Schedule)
`cron` is for tasks that run on a regular schedule. You manage it with `crontab -e`.
Format: `minute hour day month weekday command`
```cron
0 3 * * * /home/user/scripts/backup.sh
```
This runs a backup at 3:00 AM every single day.

### at (One-time task)
`cron` is for "always." `at` is for "later."
```bash
echo "systemctl restart nginx" | at 04:00
```
This will run the command once at 4 AM and then never again.

### Why does this exist?
Because humans are forgetful. The system is not.

### Why cron jobs fail silently
This is the most common disaster. 
1. **Environment:** `cron` does not have your `PATH` or your aliases. **Always use absolute paths** in `crontab` (e.g., `/usr/bin/python3` instead of `python3`).
2. **Output:** If a `cron` job prints something, where does it go? Usually to a local mail file you never check. **Always redirect output to a log file**:
```cron
* * * * * /path/to/script.sh >> /var/log/myjob.log 2>&1
```

### Why should you care?
Because a well-configured `cron` system means your backups happen, your logs are rotated, and your SSL certificates are renewed while you sleep.

### When this is a bad idea
Don't use `cron` for things that need to run every few seconds. `cron`’s minimum resolution is one minute. If you need sub-minute timing, you need a different tool (or a service like a systemd timer).
