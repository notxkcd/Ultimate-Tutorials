defmodule Vanguard.Repo.Migrations.AddSubscriptionToUsers do
  use Ecto.Migration

  def change do
    alter table(:users) do
      add :subscription_status, :string, default: "free", null: false
      add :subscription_expires_at, :naive_datetime
    end
  end
end
