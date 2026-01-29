# Phase 2: The Baseline (Media Backlog)

## Media Context
File: `lib/vanguard/content.ex`
```elixir
defmodule Vanguard.Content do
  import Ecto.Query, warn: false
  alias Vanguard.Repo
  alias Vanguard.Content.BacklogItem

  def list_backlog_items do
    Repo.all(from b in BacklogItem, order_by: [desc: b.inserted_at])
  end

  def create_backlog_item(attrs \\ %{}) do
    %BacklogItem{}\n    |> BacklogItem.changeset(attrs)
    |> Repo.insert()
  end
end
```

## Backlog LiveView
File: `lib/vanguard_web/live/backlog_live.ex`
```elixir
defmodule VanguardWeb.BacklogLive do
  use VanguardWeb, :live_view
  alias Vanguard.Content

  def mount(_params, _session, socket) do
    items = Content.list_backlog_items()
    {:ok, assign(socket, items: items, title: "")}
  end

  def handle_event("add_item", %{"title" => title}, socket) do
    case Content.create_backlog_item(%{title: title}) do
      {:ok, _item} ->
        {:noreply, assign(socket, items: Content.list_backlog_items(), title: "")}
      {:error, _} ->
        {:noreply, put_flash(socket, :error, "Could not add item")}
    end
  end
end
```

### Why does this exist?
Building a "Baseline" ensures that our infrastructure is working correctly before we add domain complexity.

### Why is it done this way?
We use `handle_event/3` to handle user actions without full-page reloads.

### Why does this matter in real systems?
A working baseline allows for faster iteration and provides a fallback for testing core connectivity issues.