# PHASE 15 — Real-World sed Use

Enough theory. Here is how you actually use `sed` in the real world to get things done.

### 1. Config Editing (The most common use)
Changing a setting in a `.conf` or `.yaml` file.
```bash
# Set 'DEBUG' to 'true'
sed -i 's/^DEBUG=.*/DEBUG=true/' settings.conf
```

### 2. Stripping Comments
Cleaning up a config file so you can actually read it.
```bash
sed '/^#/d; /^$/d' config.txt # Delete comments and empty lines
```

### 3. Log Rewriting
Shortening long paths or removing sensitive data before sharing a log.
```bash
sed 's@/home/[a-z0-9]*/@/home/USER/@g' syslog
```

### 4. Mass Renaming (with a loop)
```bash
for file in *.TXT; do
  new=$(echo $file | sed 's/TXT/txt/')
  mv "$file" "$new"
done
```

### 5. Extracting a specific block
Extracting only the "Body" of an email or a specific function from a file.
```bash
sed -n '/function start()/,/}/p' script.js
```

### Why does this exist?
It exists because automation is better than manual editing. If you have to do the same edit on 10 servers, you don't `ssh` and `vim`. You `ssh` and `sed`.

### Why should you care?
Because these one-liners are the "building blocks" of system administration. Once you have a few of these in your `history`, you become exponentially faster.

### When this is a bad idea
Don't use `sed` to edit a database or a complex binary format. Just because you *can* run `sed` on a `.sqlite` file doesn't mean you *should*. You will corrupt it.
