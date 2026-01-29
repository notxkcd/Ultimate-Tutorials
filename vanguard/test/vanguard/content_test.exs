defmodule Vanguard.ContentTest do
  use Vanguard.DataCase
  alias Vanguard.Content

  describe "videos" do
    alias Vanguard.Content.Video

    @valid_attrs %{title: "Inception", category: "sci-fi", duration_seconds: 9000}

    test "list_videos/0 returns all videos" do
      {:ok, video} = Content.create_video(@valid_attrs)
      assert Content.list_videos() == [video]
    end

    test "create_video/1 with valid data creates a video" do
      assert {:ok, %Video{} = video} = Content.create_video(@valid_attrs)
      assert video.title == "Inception"
    end

    test "create_video/1 with invalid data returns error changeset" do
      assert {:error, %Ecto.Changeset{}} = Content.create_video(%{title: nil})
    end
  end
end
