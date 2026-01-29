# Phase 0: Planning & Architecture

Vanguard is designed as a content platform to demonstrate Phoenix and LiveView's strengths.

## Data Model & UUIDs
We use Binary IDs (UUIDs) for all primary keys to enhance security and scalability.

```elixir
# config/config.exs snippet
config :vanguard,
  ecto_repos: [Vanguard.Repo],
  generators: [binary_id: true]
```

### Why does this exist?
UUIDs prevent "Insecure Direct Object Reference" (IDOR) attacks where an attacker can guess IDs by incrementing integers.

### Why is it done this way?
By defining Contexts early, we prevent "Spaghetti Code" where the web layer knows too much about the database structure.

### Why does this matter in real systems?
Proper planning prevents costly database refactors later in the project lifecycle.