# Phase 1: Foundation

The foundation of Vanguard is a standard Phoenix 1.7+ application.

## Core Application
File: `lib/vanguard/application.ex`
```elixir
defmodule Vanguard.Application do
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      Vanguard.Repo,
      {DNSCluster, query: Application.get_env(:vanguard, :dns_cluster_query) || :scope},
      {Phoenix.PubSub, name: Vanguard.PubSub},
      VanguardWeb.Endpoint
    ]

    opts = [strategy: :one_for_one, name: Vanguard.Supervisor]
    Supervisor.start_link(children, opts)
  end
end
```

## Router Configuration
File: `lib/vanguard_web/router.ex`
```elixir
defmodule VanguardWeb.Router do
  use VanguardWeb, :router

  pipeline :browser do
    plug :accepts, ["html"]
    plug :fetch_session
    plug :fetch_live_flash
    plug :put_root_layout, html: {VanguardWeb.Layouts, :root}
    plug :protect_from_forgery
    plug :put_secure_browser_headers
  end

  scope "/", VanguardWeb do
    pipe_through :browser

    get "/", PageController, :home
    live "/library", LibraryLive, :index
  end
end
```

### Why does this exist?
The supervision tree allows Elixir to be "Self-Healing." If the database connection drops, only that part of the tree restarts.

### Why is it done this way?
We use `VanguardWeb` as a macro-provider to keep our controllers and LiveViews clean and consistent.

### Why does this matter in real systems?
A clean foundation allows for 99.999% uptime, as isolated failures don't crash the entire application.