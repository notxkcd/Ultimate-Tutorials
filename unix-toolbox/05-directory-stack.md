# PHASE 5 — pushd, popd, dirs (Directory Stack)

Navigation is the most common shell activity. Most people use `cd` and `cd -`. But if you're jumping between three or four different deep directories, `cd -` isn't enough. You need the **Directory Stack**.

### What problem they solve
You are in `/home/user/projects/website/src/components/ui/buttons` and you need to go to `/etc/nginx/sites-available` to check a config, but you want to come **straight back**.

### How it works
- `pushd /etc/nginx`: Moves you to that directory and "pushes" your previous location onto a stack.
- `popd`: Takes the top directory off the stack and moves you back there.
- `dirs -v`: Shows you the current stack.

### Practical Workflow
Think of `pushd` as "bookmarks with memory."
```bash
pushd ~/code/project_a
# work work work
pushd /var/log
# check logs
popd
# back in project_a
popd
# back where you started
```

### Why most people never learn these
Because they have short names that don't look like English and they aren't "mandatory." You can survive with just `cd`. 

### Why once you do, you never stop
Because it removes the "where was I?" mental tax. You can dive deep into a filesystem and "unwind" your path perfectly without having to type long absolute paths.

### Why people misuse this
They forget they have a stack. If you `pushd` ten times but never `popd`, your stack is just a mess of old directories. Keep it clean. Use it for temporary detours.
