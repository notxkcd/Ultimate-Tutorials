# PHASE 16 — sed Myths

People say a lot of things about `sed`. Most of them are lazy excuses for not learning a fundamental tool.

### Myth 1: "sed is unreadable"
`sed` is only unreadable if you try to use it for things it wasn't meant for. A simple substitution is perfectly readable. If your `sed` script looks like a cat walked on the keyboard, it's probably because you're using BRE instead of ERE, or you're trying to do too much in one line.

### Myth 2: "sed is obsolete"
People have been saying this since the 90s. Yet, every CI/CD pipeline, every Dockerfile, and every cloud-init script still uses `sed`. Why? Because it’s small, it’s fast, and it’s **everywhere**. It’s the "C" of text editors.

### Myth 3: "just use Perl"
Perl is great. Perl is also a 50MB dependency that might not be on the minimal container image you are using. `sed` is usually 100KB and is part of the base system. 

### Why these are lazy takes
These myths are usually spread by people who find the "Pattern Space" confusing. They would rather pull in a massive dependency than spend 20 minutes learning how a stream editor works.

### Why should you care?
Because a real minimalist values "standard" tools. `sed` is a standard. If you know `sed`, you can work on any Unix system in the world.

### Why this is painful
The "unreadable" myth exists because `sed` doesn't have a verbose mode. There is no `sed --explain`. You have to know the alphabet.
