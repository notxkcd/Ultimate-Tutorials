# Phase 3: Refactoring to Domain Models

## Video Schema
File: `lib/vanguard/content/video.ex`
```elixir
defmodule Vanguard.Content.Video do
  use Ecto.Schema
  import Ecto.Changeset

  @primary_key {:id, :binary_id, autogenerate: true}
  schema "videos" do
    field :title, :string
    field :description, :string
    field :thumbnail_url, :string
    field :video_url, :string
    field :duration_seconds, :integer
    field :category, :string

    timestamps()
  end
end
```

## Library Grid UI
File: `lib/vanguard_web/live/library_live.ex`
```elixir
def render(assigns) do
  ~H"""
  <div class="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-4 gap-6">
    <%= for video <- @videos do %>
      <div class="bg-white rounded-xl shadow-sm overflow-hidden border border-gray-100">
        <div class="aspect-video bg-gray-200">
          <img src={video.thumbnail_url} class="object-cover w-full h-full" />
        </div>
        <div class="p-4">
          <h3 class="font-bold text-lg"><%= video.title %></h3>
        </div>
      </div>
    <% end %>
  </div>
  """
end
```

### Why does this exist?
Generic data (strings) must become structured domain entities to support rich metadata and filtering.

### Why is it done this way?
We used a database index on `:category` to ensure fast filtering as the library grows.

### Why does this matter in real systems?
Proper domain modeling prevents technical debt and allows for features like search to be implemented easily.