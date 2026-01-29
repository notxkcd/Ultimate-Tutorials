# Phase 5: Core Features (Streaming & Progress)

## Watch Progress Persistence
File: `lib/vanguard/engagement.ex`
```elixir
def upsert_progress(user_id, video_id, attrs) do
  case get_progress(user_id, video_id) do
    nil ->
      %WatchProgress{}
      |> WatchProgress.changeset(Map.merge(attrs, %{user_id: user_id, video_id: video_id}))
      |> Repo.insert()
    progress ->
      progress
      |> WatchProgress.changeset(attrs)
      |> Repo.update()
  end
end
```

## Video Player State
File: `lib/vanguard_web/live/watch_live.ex`
```elixir
def handle_event("pause", %{"position" => position}, socket) do
  user = socket.assigns.current_user
  video = socket.assigns.video
  {:ok, _} = Engagement.upsert_progress(user.id, video.id, %{last_position_seconds: position})
  {:noreply, assign(socket, playing: false, current_position: position)}
end
```

### Why does this exist?
Watch progress allows for a seamless experience across devices.

### Why is it done this way?
We use a unique index on `[user_id, video_id]` at the database level to prevent duplicate records.

### Why does this matter in real systems?
Data integrity is paramount in production systems with many concurrent updates.