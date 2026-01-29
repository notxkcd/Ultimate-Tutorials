# PHASE 7 — Arguments & Input

A script that doesn't take arguments is just a hard-coded list. A script that takes arguments is a tool.

### Special Variables
- `$0`: The name of the script itself.
- `$1, $2, ...`: The first, second, etc., arguments.
- `$#`: The number of arguments passed.
- `$@`: All arguments as separate quoted strings (use this 99% of the time).
- `$*`: All arguments as one single string (rarely what you want).

### Example
```bash
#!/bin/bash
echo "Script name: $0"
echo "First arg: $1"
echo "All args: $@"
```

### Parsing Arguments with `getopts`
If your script takes flags (like `-f` or `-v`), don't try to parse them manually. Use `getopts`.
```bash
while getopts "vf:" opt; do
    case $opt in
        v) verbose=1 ;;
        f) file=$OPTARG ;;
        *) echo "Usage: $0 [-v] [-f file]" ; exit 1 ;;
    esac
done
```

### Why does this exist?
Arguments exist to make scripts reusable. Instead of having `backup_luke.sh` and `backup_bob.sh`, you have `backup.sh $USER`.

### Why is it done this way?
It follows the Unix convention. Every program gets an array of strings from the kernel when it starts. Bash just gives you a convenient way to access those strings.

### Why should you care?
Because a good CLI tool is easy to use and automate. If your script uses positional arguments correctly, people can use it in their own pipes and scripts.

### Why people write bad CLI tools
They don't provide a `--help` or `-h` option. They don't check if the required arguments were actually provided. They don't use standard flag names.

### When this is a bad idea
Don't use too many positional arguments. If your script requires `myscript.sh arg1 arg2 arg3 arg4 arg5`, nobody will remember what they do. Use flags (`-f`, `-u`, etc.) instead.
