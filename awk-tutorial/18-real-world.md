# PHASE 18 — Real-World AWK Use

AWK isn't a museum piece. It’s used every day by the people who keep the internet running.

### Log Analysis
Want to see which IP addresses are hitting your web server the most?
```bash
awk '{count[$1]++} END {for (i in count) print count[i], i}' access.log | sort -rn | head -n 10
```

### Data Cleanup
Converting a messy spreadsheet export into a clean CSV for a database import.
```awk
# remove leading/trailing whitespace and convert tabs to commas
{
    gsub(/^[ 	]+|[ 	]+$/, "")
    gsub(/[ 	]+/, ",")
    print
}
```

### Reports
Generating a summary of a directory's disk usage.
```bash
ls -l | awk '{sum += $5} END {print "Total bytes:", sum}'
```

### Automation
Writing a script that takes the output of `ps` and kills all processes belonging to a specific user that have been running for more than an hour.

### Why does this exist?
Because "real world" data is never formatted exactly the way you need it. AWK is the bridge between the data you have and the data you want.

### Why should you care?
Because a sysadmin who knows AWK can solve a problem in 30 seconds that would take an "engineer" 30 minutes to solve in Python.

### Why sysadmins still use AWK
It's always there. It's on your router, it's on your server, it's on your laptop. It has no dependencies. It just works.
