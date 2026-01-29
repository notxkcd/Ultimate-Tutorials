# Installing Elixir

Before we can start our journey, we need the tools. To run Elixir, you actually need two things: **Erlang** (the engine) and **Elixir** (the language).

The good news is that most modern installation methods handle both for you.

## The Recommended Way: asdf or rtx/mise
If you are on macOS or Linux, the "professional" way to install Elixir is using a version manager like `asdf` or `mise`. 
- **Why?** Because different projects often use different versions of Elixir. Version managers let you switch between them instantly.

## The Simple Way
If you just want to get started quickly:
- **macOS:** `brew install elixir`
- **Windows:** Download the installer from [elixir-lang.org](https://elixir-lang.org/install.html).
- **Linux:** Most package managers (`apt`, `pacman`, `dnf`) have it, but they are often out of date. 

## How to Verify
Open your terminal and type:
```bash
elixir --version
```
You should see something like:
`Erlang/OTP 26 [erts-14.0] ... Elixir 1.15.4 (compiled with Erlang/OTP 26)`

## Why does this exist? (The Tooling)

When you install Elixir, you get three main tools:
1. `elixir`: Runs an Elixir script or application.
2. `elixirc`: Compiles Elixir code into BEAM bytecode.
3. `iex`: The **Interactive Elixir** shell (This will be your best friend).

## Why is it done this way?

You might notice that Elixir versions are often tied to specific Erlang versions. 
**Why?** Because Elixir is constantly taking advantage of new features added to the BEAM. It's a symbiotic relationship. When you install Elixir, you are essentially installing a modern interface for a very powerful, time-tested engine.

## Why does this matter in real systems?

Getting your environment right from the start prevents "it works on my machine" bugs later. In Elixir, we value **reproducibility**. The tools you use to install Elixir today are the same ones you'll use to manage production servers later.

---

### Exercise
1. Install Elixir using your preferred method.
2. Run `elixir --version` and make sure it works.
3. Type `iex` in your terminal. If you see a prompt that looks like `iex(1)>`, you are ready to move to the next section. (To exit `iex`, press `Ctrl+C` twice).
