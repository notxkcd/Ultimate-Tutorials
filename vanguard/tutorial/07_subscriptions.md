# Phase 7: Payments / Transactions (SIMULATED)

Vanguard implements a tiered access model where "Premium" content is restricted to subscribed users.

## Billing Logic
File: `lib/vanguard/billing.ex`
```elixir
def subscribe_user(user, plan) do
  attrs = %{
    subscription_status: "premium",
    subscription_expires_at: NaiveDateTime.add(NaiveDateTime.utc_now(), 30, :day)
  }
  user
  |> User.registration_changeset(attrs)
  |> Repo.update()
end
```

## Policy Enforcement
File: `lib/vanguard/accounts/policy.ex`
```elixir
def can_watch_video?(user, %{category: "premium"}) do
  user.subscription_status == "premium"
end
def can_watch_video?(_user, _video), do: true
```

### Why does this exist?
Tiered subscriptions allow for monetization and sustainable growth of the content platform.

### Why is it done this way?
By isolating billing logic into its own context, we can easily swap the simulation for a real provider like Stripe in the future.

### Why does this matter in real systems?
Payment data integrity is critical. A dedicated context ensures that all billing-related state changes follow strict business rules.
