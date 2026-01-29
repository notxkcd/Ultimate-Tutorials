# Phase 10: Production Readiness

Vanguard is prepared for production through secure configuration and error handling.

## Runtime Configuration
File: `config/runtime.exs`
```elixir
secret_key_base = System.get_env("SECRET_KEY_BASE") || raise "missing SECRET_KEY_BASE"

config :vanguard, VanguardWeb.Endpoint,
  http: [port: String.to_integer(System.get_env("PORT") || "4000")],
  secret_key_base: secret_key_base
```

## Custom Error UI
File: `lib/vanguard_web/controllers/error_html.ex`
```elixir
def render("404.html", _assigns) do
  ~H"""
  <div class="bg-black text-white text-center">
    <h1>404</h1>
    <p>Content not found.</p>
  </div>
  """
end
```

### Why does this exist?
Runtime configuration ensures that sensitive data (passwords, keys) is never stored in the source code.

### Why is it done this way?
We use environment variables to make the application portable across different cloud providers (AWS, Fly.io, Heroku).

### Why does this matter in real systems?
Proper error handling prevents "Information Leakage" (like showing database traces to users) and maintains the platform's professional appearance during failures.
