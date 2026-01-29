defmodule VanguardWeb.LibraryLiveTest do
  use VanguardWeb.ConnCase
  import Phoenix.LiveViewTest
  alias Vanguard.Content

  describe "Library Index" do
    # This would require the Auth helpers which we've designed conceptually
    # setup [:register_and_log_in_user]

    test "renders library with videos", %{conn: conn} do
      {:ok, video} = Content.create_video(%{title: "Matrix", category: "action"})
      
      # For the sake of this test simulation, we assume an open route or a mocked user
      {:ok, _view, html} = live(conn, "/library")

      assert html =~ "Media Library"
      assert html =~ video.title
    end
  end
end
