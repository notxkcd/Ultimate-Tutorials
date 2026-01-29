# Vanguard

Vanguard is a professional, full-stack cinematic content platform built with Elixir, Phoenix, and LiveView. It serves as a demonstration of high-performance, real-time web architecture using the BEAM virtual machine.

## Features

- **Media Library:** A responsive grid view of available content with categories and metadata.
- **Real-time Video Player:** A stateful LiveView interface for watching content.
- **Watch Progress:** Persistent tracking of user engagement, allowing users to resume videos where they left off.
- **Identity & Security:** Secure authentication system using Bcrypt and token-based session management.
- **Subscription Model:** Simulated tiered access (Free vs. Premium) with atomic billing logic.
- **Role-Based Access Control:** Differentiated permissions for Viewers and Admins.
- **Optimized UI:** High-performance rendering of large collections using Phoenix Streams.

## Prerequisites

To run this project, you will need:

- **Elixir:** 1.14 or later
- **Erlang:** 25 or later
- **PostgreSQL:** 14 or later

## Getting Started

Follow these steps to set up and run Vanguard on your local machine:

### 1. Install Dependencies
Download the required Elixir packages:
```bash
mix deps.get
```

### 2. Configure the Database
Ensure your PostgreSQL server is running. Update `config/dev.exs` with your database credentials if they differ from the defaults (username: `postgres`, password: `postgres`).

### 3. Setup the Database
Create the database, run migrations, and seed the initial data:
```bash
mix ecto.setup
```

### 4. Run the Phoenix Server
Start the application and the interactive LiveView environment:
```bash
mix phx.server
```

You can now access the application at [http://localhost:4000](http://localhost:4000).

## Learning the Architecture

Vanguard was built through an iterative evolution process. You can find the detailed architectural guide and step-by-step tutorial in the `tutorial/` directory:

- [Project Overview](tutorial/index.md)
- [Phase 0: Planning & Architecture](tutorial/00_planning.md)
- [Phase 5: Streaming Features](tutorial/05_streaming_features.md)
- [Phase 11: Professional Architecture](tutorial/11_professional_architecture.md)

## Production Deployment

This application is ready for production using Elixir Releases.
1. Set the required environment variables: `DATABASE_URL`, `SECRET_KEY_BASE`, `PHX_HOST`, and `PORT`.
2. Assemble the release:
```bash
MIX_ENV=prod mix release
```
3. Run the migrations and start the server:
```bash
_build/prod/rel/vanguard/bin/vanguard eval "Vanguard.Release.migrate"
_build/prod/rel/vanguard/bin/vanguard start
```
