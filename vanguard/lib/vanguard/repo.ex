defmodule Vanguard.Repo do
  use Ecto.Repo,
    otp_app: :vanguard,
    adapter: Ecto.Adapters.Postgres
end
