# Unit and Integration Testing: LiveViewTest

Testing LiveView is unique because we aren't testing "functions"; we are testing a **Process**.

## The Testing Flow
1.  **Spawn:** Start the LiveView in a test process.
2.  **Verify:** Check the initial HTML.
3.  **Interact:** Simulate a click or a form submission.
4.  **Assert:** Check that the HTML changed as expected.

File: `test/lumina_web/live/light_live_test.exs`

```elixir
defmodule LuminaWeb.LightLiveTest do
  use LuminaWeb.ConnCase
  import Phoenix.LiveViewTest

  test "increments brightness on click", %{conn: conn} do
    # 1. Start the LiveView
    {:ok, view, _html} = live(conn, "/light")

    # 2. Assert initial state
    assert render(view) =~ "Brightness: 10%"

    # 3. Click the 'up' button
    view 
    |> element("button", "Up") 
    |> render_click()

    # 4. Assert new state
    assert render(view) =~ "Brightness: 20%"
  end
end
```

## Why does this exist?
Testing exists to ensure **Correctness across Changes**. 
Because LiveView is highly interactive, "manual testing" (clicking through the site) is slow and unreliable. Automated tests can check 100 different scenarios in a fraction of a second.

## Why is it done this way? (Real Process Testing)
`Phoenix.LiveViewTest` doesn't just "mock" the HTML; it actually **starts a real LiveView process** in your test environment. 
**Why?** So you are testing the real lifecycle, the real events, and the real state updates. This makes your tests incredibly reliable.

## Why does this matter in real systems?
In real systems, **Regressions** (breaking old features while adding new ones) are a constant threat. 
A solid suite of LiveView tests acts as a "Safety Net." It allows you to refactor your code or upgrade your dependencies with the confidence that the core functionality of your site still works exactly as it should.

---

### Reflection
Focus your tests on the **User's Perspective**. Don't test the internal `assigns`; test the HTML that the user actually sees. This makes your tests "Resilient to Refactoring." If you change your internal logic but the UI stays the same, your tests should still pass.
