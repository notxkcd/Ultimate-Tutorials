defmodule VanguardWeb.VideoComponents do
  use VanguardWeb, :html

  attr :video, :any, required: true

  def video_card(assigns) do
    ~H"""
    <div id={"video-#{@video.id}"} class="bg-white rounded-xl shadow-sm overflow-hidden border border-gray-100 transition hover:shadow-md">
      <div class="aspect-video bg-gray-200 relative">
        <img src={@video.thumbnail_url || "/images/placeholder.png"} class="object-cover w-full h-full" />
      </div>
      <div class="p-4">
        <span class="text-xs font-medium text-indigo-600 uppercase tracking-wider">
          <%= @video.category %>
        </span>
        <h3 class="font-bold text-lg mt-1"><%= @video.title %></h3>
      </div>
    </div>
    """
  end
end
