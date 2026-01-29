# Phase 6: Authorization & Roles

## Centralized Policy
File: `lib/vanguard/accounts/policy.ex`
```elixir
defmodule Vanguard.Accounts.Policy do
  alias Vanguard.Accounts.User

  def can_upload_video?(%User{role: "admin"}), do: true
  def can_upload_video?(_), do: false
end
```

## UI Access Control
File: `lib/vanguard_web/live/library_live.ex`
```elixir
<header class="flex justify-between items-center mb-8">
  <h1 class="text-3xl font-bold">Media Library</h1>
  <%= if Vanguard.Accounts.Policy.can_upload_video?(@current_user) do %>
    <button class="bg-indigo-600 text-white px-4 py-2 rounded-lg">
      Add Video
    </button>
  <% end %>
</header>
```

### Why does this exist?
Authorization ensures only qualified users can perform sensitive actions like content uploads.

### Why is it done this way?
A centralized `Policy` module makes the permission logic reusable and easy to audit.

### Why does this matter in real systems?
"Defense in Depth" requires checking permissions at multiple layers (UI, Route, and Context).