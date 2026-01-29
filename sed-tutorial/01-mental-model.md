# PHASE 1 — The sed Mental Model

To use `sed` without going insane, you have to understand how it "thinks." It is not like a word processor. It is more like a conveyor belt.

### Stream Editing
`sed` works in a cycle:
1. **Read** a line from the input stream.
2. **Execute** your commands on that line.
3. **Print** the result (unless you told it not to).
4. **Repeat** for the next line.

### Pattern Space
This is the "workspace." When `sed` reads a line, it puts it in the **Pattern Space**. Every command you run (like "replace X with Y") happens inside this space. At the end of the cycle, the pattern space is emptied (printed to the screen).

### Hold Space
This is the "clipboard." It is a separate, secondary buffer. You can move text from the pattern space to the hold space to "save it for later." 
- `h`: Copy pattern space to hold space.
- `g`: Copy hold space back to pattern space.

### Why this model is weird
It’s weird because you can't see what’s happening. It’s all in memory. You have to visualize the text moving in and out of these two "spaces."

### Why it is powerful
It is powerful because it allows for "state." You can remember what was on the previous line and use it to edit the current line.

### Why is it done this way?
It was designed to be used on teletype machines and slow terminals. It minimizes the amount of data stored and the amount of text printed.

### Why should you care?
If you only use `sed` for `s/find/replace/`, you don't need to know this. But the moment you want to do something complex—like "delete the line *after* the one that contains 'ERROR'"—you need to understand the pattern space.

### Why this is painful
The hold space is notoriously difficult to use. It’s like trying to do a puzzle in the dark. Most people (rightfully) avoid it and use `awk` when they need to remember state across lines.
