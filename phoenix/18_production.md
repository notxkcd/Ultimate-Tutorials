# Releases & Config

Shipping a Phoenix app is different from shipping a script. We build a **Release**.

## Environment Separation
Phoenix uses different config files for different stages:
- `config/dev.exs`: Focused on developer productivity (reloading code).
- `config/test.exs`: Focused on speed and isolation.
- `config/runtime.exs`: Focused on **Security** and **Environment Variables**.

## Building the Release
We use `mix release`. This creates a self-contained folder with:
1. The Erlang VM.
2. The Elixir standard library.
3. Your compiled code and all dependencies.

## Why does this exist?
Releases exist to eliminate the **"It works on my machine"** problem. 
When you build a release, you are packaging everything the app needs to run. You don't need to install Elixir or Erlang on your production server—you just copy the folder and run it.

## Why is it done this way? (Runtime Config)
In modern production (like Docker or Kubernetes), we don't know the database password or the domain name when we compile the code. 
**Why?** Because those things change between "Staging" and "Production." `runtime.exs` allows Phoenix to read these values from the environment **when the app starts**, keeping your secrets safe and your build portable.

## Why does this matter in real systems?
In large systems, **Observability** is key. 
When you deploy a Phoenix release, you can "Remote Attach" to the running server. 
- You can run `Observer` to see memory usage.
- You can change the logging level on the fly.
- You can even fix a bug in a running system without restarting (Hot Code Reloading).
This level of control is what makes Elixir/Phoenix the choice for "Always-On" infrastructure.

---

### Reflection
Never put secrets (like API keys) in `config.exs` or `dev.exs`. Always use `System.get_env("KEY_NAME")` in `runtime.exs`. This is the professional way to handle sensitive data.
