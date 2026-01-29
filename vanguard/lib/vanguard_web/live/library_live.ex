defmodule VanguardWeb.LibraryLive do
  use VanguardWeb, :live_view
  alias Vanguard.Content
  import VanguardWeb.VideoComponents

  def mount(_params, _session, socket) do
    {:ok, stream(socket, :videos, Content.list_videos())}
  end

  def render(assigns) do
    ~H"""
    <div class="p-8">
      <header class="flex justify-between items-center mb-8">
        <h1 class="text-3xl font-bold">Media Library</h1>
        <%= if Vanguard.Accounts.Policy.can_upload_video?(@current_user) do %>
          <button class="bg-indigo-600 text-white px-4 py-2 rounded-lg">Add Video</button>
        <% end %>
      </header>

      <div id="library-grid" phx-update="stream" class="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-4 gap-6">
        <%= for {id, video} <- @streams.videos do %>
          <.video_card id={id} video={video} />
        <% end %>
      </div>
    </div>
    """
  end
end
