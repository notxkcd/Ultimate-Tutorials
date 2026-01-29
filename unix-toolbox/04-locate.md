# PHASE 4 — locate (Fast, but Lying)

`find` walks the actual filesystem. This is slow but accurate. `locate` looks at a database. This is instant but potentially wrong.

### Basic Usage
```bash
locate "filename"
```

### Why does this exist?
Because sometimes you know a file is "somewhere" on the disk, but you don't want to wait 30 seconds for `find` to crawl every directory. 

### How the database works
Most Linux systems run a background job (usually via `cron`) that runs `updatedb`. This job crawls the whole disk and stores the location of every file in a database (usually `/var/lib/mlocate/mlocate.db`).

### Speed vs Accuracy Tradeoff
`locate` is nearly instantaneous because it's just a database query. But if you created a file five minutes ago, `locate` won't find it because `updatedb` hasn't run yet.

### When locate is perfect
- You're looking for a system file or a library you installed weeks ago.
- You're looking for a configuration file but can't remember if it's in `/etc` or `/usr/local/etc`.

### When locate will betray you
- You just downloaded or created a file and need to find it now.
- You're working in a directory that is constantly changing.

### Why people misuse this
They use `locate` when they should use `find`. If you need to search based on file size or modification time, `locate` can't help you. It only knows names.

### Pro-Tip
If you know you just added files, you can manually run `sudo updatedb` before running `locate`.
