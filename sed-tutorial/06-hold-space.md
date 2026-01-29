# PHASE 6 — Pattern Space vs Hold Space

This is the part where most people give up on `sed`. It is the "hard mode" of stream editing.

### The Concept
- **Pattern Space**: The conveyor belt. Text comes in, gets edited, goes out.
- **Hold Space**: The shelf. You can put text here to keep it safe while you process other lines.

### The Commands
- `h`: **H**old. Overwrite hold space with pattern space.
- `H`: **H**old (Append). Add pattern space to hold space.
- `g`: **G**et. Overwrite pattern space with hold space.
- `G`: **G**et (Append). Add hold space to pattern space.
- `x`: e**X**change. Swap pattern space and hold space.

### Why does this exist?
It exists to allow `sed` to perform tasks that require "memory." For example, if you want to move the first line of a file to the end, you need a place to "hold" that first line while you process the rest of the file.

### Why is it done this way?
It follows the minimalist "one-letter command" philosophy. It’s a primitive way to handle variables without actually having variables.

### Why should you care?
You probably shouldn't. 99% of `sed` users never touch the hold space. But if you want to be a `sed` wizard—the kind who can reverse the lines of a file using only six characters—this is how you do it.

### Why people hate this
It is completely invisible. You have to maintain the state of two different buffers in your head. There is no debugger. There is no "print hold space" command (unless you `x` it into the pattern space).

### When this is a bad idea
Almost always. If your problem requires the hold space, you are usually better off using `awk`. `awk` has real variables, arrays, and logic. Using the hold space is a flex, but it’s rarely the most practical solution.
