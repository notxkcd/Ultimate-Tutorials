# Phase 4: Identity & Authentication

## User Schema with Bcrypt
File: `lib/vanguard/accounts/user.ex`
```elixir
defp maybe_hash_password(changeset, opts) do
  password = get_change(changeset, :password)
  if password do
    changeset
    |> put_change(:hashed_password, Bcrypt.hash_pwd_salt(password))
    |> delete_change(:password)
  else
    changeset
  end
end
```

## LiveView Auth Hook
File: `lib/vanguard_web/user_auth.ex`
```elixir
def on_mount(:ensure_authenticated, _params, session, socket) do
  case mount_current_user(session) do
    {:ok, user} ->
      {:cont, Phoenix.Component.assign(socket, :current_user, user)}
    {:error, _} ->
      {:halt, Phoenix.LiveView.redirect(socket, to: ~p"/users/log_in")}
  end
end
```

### Why does this exist?
Authentication protects user data and allows for personalized features like watch history.

### Why is it done this way?
We use `on_mount` hooks to ensure LiveView processes are authenticated at the moment of connection.

### Why does this matter in real systems?
Using Bcrypt and field redaction prevents sensitive credentials from being exposed in logs or brute-forced.