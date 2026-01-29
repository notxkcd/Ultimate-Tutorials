# Mix & Project Structure

Up until now, we've mostly been working in IEx or single files. In the real world, Elixir projects are managed by a tool called **Mix**.

## What is Mix?
Mix is Elixir's build tool. It handles:
- Creating new projects (`mix new`).
- Managing dependencies (`mix deps.get`).
- Running tests (`mix test`).
- Compiling code.
- Managing the environment (dev, test, prod).

## Creating a Project
When you run `mix new my_app`, it creates a standardized folder structure:
- `lib/`: Where your code lives.
- `test/`: Where your tests live.
- `config/`: Configuration for different environments.
- `mix.exs`: The heart of the project (configures name, version, and dependencies).

## Why does this exist?

Mix exists to ensure that **Every Elixir project looks the same**. 

Whether you are joining a tiny startup or a massive enterprise, if they use Elixir, you will know exactly where to find the code, where the tests are, and how to add a library. This "Consistency" is one of Elixir's greatest strengths.

## Why is it done this way? (The `mix.exs` File)

The `mix.exs` file is just Elixir code. It's not a JSON or YAML file. 
**Why?** Because it allows your project configuration to be dynamic. You can use Elixir functions to decide which dependencies to load based on the operating system or the environment.

## Why does this matter in real systems?

Mix integrates with **Hex**, the Elixir package manager. 
When you need to talk to Redis, or parse JSON, or connect to a database, you just add a line to your `mix.exs` and run `mix deps.get`. Hex ensures that you get the right versions and that they are compatible with each other. 

It turns the "complex mess" of dependency management into a single, reliable command.

---

### Reflection
Open your terminal and run `mix new explorer`. Look at the files it created. Notice how `lib/explorer.ex` already has a simple module structure. This "scaffolding" is designed to get you from "idea" to "running code" as fast as possible.
