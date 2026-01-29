defmodule VanguardWeb.ErrorHTML do
  use VanguardWeb, :html

  def render("404.html", _assigns) do
    ~H"""
    <div class="min-h-screen flex items-center justify-center bg-black text-white p-8">
      <div class="text-center">
        <h1 class="text-6xl font-bold text-indigo-500">404</h1>
        <p class="text-xl mt-4">This content has been lost in the void.</p>
        <a href="/" class="mt-8 inline-block bg-white text-black px-6 py-2 rounded-full font-bold">
          Return Home
        </a>
      </div>
    </div>
    """
  end

  def render("500.html", _assigns) do
    "Internal Server Error"
  end
end
