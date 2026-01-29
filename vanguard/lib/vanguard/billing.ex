defmodule Vanguard.Billing do
  alias Vanguard.Repo
  alias Vanguard.Accounts.User

  def subscribe_user(user, plan) do
    attrs = case plan do
      "premium" -> 
        %{
          subscription_status: "premium",
          subscription_expires_at: NaiveDateTime.add(NaiveDateTime.utc_now(), 30, :day)
        }
      _ -> 
        %{subscription_status: "free", subscription_expires_at: nil}
    end

    user
    |> User.registration_changeset(attrs)
    |> Repo.update()
  end
end
