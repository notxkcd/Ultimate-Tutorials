# Configuration & Releases

Once your app is built and tested, you need to ship it. In Elixir, we don't just "copy the source code" to the server. We build a **Release**.

## What is a Release?
A Release is a self-contained directory that contains:
- Your compiled code (bytecode).
- All your dependencies.
- A tiny version of the Erlang VM (the BEAM).
- All the configuration files.

When you run `mix release`, it creates a "package" that can run on a server that **doesn't even have Elixir installed**.

## Configuration
Elixir has a robust configuration system in `config/config.exs`. 
- `dev.exs`: Settings for your laptop.
- `test.exs`: Settings for your test suite.
- `runtime.exs`: Settings for the live server (like database passwords).

## Why does this exist?

Releases exist for **Hermeticity**. 

In languages like Python or Ruby, you often have problems because the server has a different version of a library or the language than your laptop. 
By including the VM and all dependencies in the Release, Elixir ensures that the code that ran on your laptop is **exactly** the code that runs in production.

## Why is it done this way? (The "Hot Code Reloading" Legacy)

Because Elixir comes from the telecom world, it has the ability to update a Release **while it is running** without dropping any connections. While most modern teams use Docker and simply restart the server, the architecture of Elixir's Releases still reflects this "never turn it off" philosophy.

## Why does this matter in real systems?

Releases make deployment **fast and safe**. 
You build the release once on your CI server (like GitHub Actions), and then you copy that one folder to your production servers. There is no `npm install` or `bundle install` happening on the production server, which eliminates a huge source of deployment failures.

---

### Reflection
Think about the difference between a "Script" and an "Application." A script needs an interpreter to run. An Elixir Release *is* the application. It is a complete, independent unit that knows how to run itself.

---

**End of Phase 7.** You have the tools, the tests, and the deployment strategy. You are now a professional Elixir developer. In Phase 8, we will explore the most popular part of the Elixir ecosystem: the Phoenix web framework.
