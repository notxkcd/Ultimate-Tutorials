# Phase 9: Testing

Vanguard uses a multi-layered testing strategy to ensure reliability.

## Context Testing
File: `test/vanguard/content_test.exs`
```elixir
test "create_video/1 with valid data creates a video" do
  assert {:ok, %Video{} = video} = Content.create_video(@valid_attrs)
  assert video.title == "Inception"
end
```

## LiveView Testing
File: `test/vanguard_web/live/library_live_test.exs`
```elixir
test "renders library with videos", %{conn: conn} do
  Content.create_video(%{title: "Matrix", category: "action"})
  {:ok, _view, html} = live(conn, ~p"/library")
  assert html =~ "Matrix"
end
```

### Why does this exist?
Testing provides a safety net that allows developers to refactor and add features without fear of breaking existing functionality.

### Why is it done this way?
We use the database sandbox to run tests in parallel, ensuring that the test suite remains fast even as the project grows to thousands of tests.

### Why does this matter in real systems?
Automated testing is required for Continuous Deployment (CD). It prevents "human error" from reaching production by catching bugs before the code is merged.
