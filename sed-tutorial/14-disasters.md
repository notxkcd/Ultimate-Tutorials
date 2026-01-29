# PHASE 14 — Common sed Disasters

Because `sed` is a sharp tool, it’s easy to cut yourself. Most `sed` disasters happen because people treat it as "magic" rather than a stream editor.

### 1. The "-i" Oversight
Using `sed -i` without testing the regex first. You run the command, it finishes instantly, and you realize you just deleted 50% of your production database config because your regex was too broad.
**Fix**: Always test without `-i` first, or use a backup extension (`-i.bak`).

### 2. Regex Gone Wrong
Using `.*` (greedy match) when you shouldn't.
```bash
# Before: <b>Hello</b> <i>World</i>
sed 's/<b>.*<\/b>/REPLACED/'
# After: REPLACED <i>World</i> (Wait, what happened to the 'Hello'?)
```
`sed` matched from the first `<b>` to the **last** `</b>`. 

### 3. Delimiter Confusion
Trying to edit paths using `/` as a delimiter and forgetting to escape one. 
```bash
sed 's//usr/bin//usr/local/bin/' # This will fail or do something weird
```
**Fix**: Use a different delimiter like `@` or `|`.

### 4. Accidental Data Loss with "d"
Deleting lines based on a regex that matches more than you expected.
```bash
sed '/user/d' /etc/passwd # You just deleted every line that mentions a user
```

### Why backups matter
In a world of `sed -i`, the only thing between you and a 3 AM recovery session is a backup. If you are using `sed` in a script, make sure you are working on a copy or have a way to revert.

### Why should you care?
Because your reputation as a "Unix expert" lasts only as long as you don't break the system. `sed` disasters are a rite of passage, but they are expensive ones.
