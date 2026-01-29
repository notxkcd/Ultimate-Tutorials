# PHASE 18 — Common Bash Myths

There are people who will tell you Bash is a relic of the past. They are usually trying to sell you a "modern" alternative that you don't need.

### Myth 1: "Bash is obsolete"
Bash is as obsolete as the hammer. It is a fundamental tool. As long as there are Linux servers, there will be Bash.

### Myth 2: "Bash is unreadable"
Bash is unreadable if you write it poorly. If you use meaningful variable names, quote your variables, use functions, and use `set -e`, Bash is perfectly readable. The problem isn't the language; it's the cargo-culting.

### Myth 3: "Just use Python for everything"
Python is great for many things, but it's a "heavy" dependency for a simple backup script. Bash is already there. Bash starts faster. Bash handles pipelines more naturally. Use the right tool for the job.

### Why these are lazy takes
It's easier to say "this is bad" than it is to learn the nuances of quoting and exit codes. Most people who hate Bash just haven't taken the time to understand its mental model.

### Why should you care?
Because a "Senior" developer knows multiple tools and when to use them. They don't have "religious" attachments to a single language. They use Bash where it makes sense and move on.

### Why this survived for decades
Because it's "good enough." It solves a specific problem (orchestration) in a way that is simple to understand once you get past the initial syntax hurdles.
