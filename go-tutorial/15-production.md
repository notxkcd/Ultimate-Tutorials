# PHASE 15 — Writing Production Go

Writing code that works is the first step. Writing code that can survive in production for years is the second.

### Logging
Don't just use `fmt.Println`. Use a structured logger (like `slog` from the standard library).
```go
slog.Info("user logged in", "user_id", 123)
```
Structured logs (JSON) are easier to search in tools like Datadog or ELK.

### Configuration
Use environment variables for secrets (API keys, database passwords) and a config file (YAML/JSON) for other settings.
```go
port := os.Getenv("PORT")
```

### Graceful Shutdown
When your app stops, it should finish current requests and close database connections cleanly.
```go
c := make(chan os.Signal, 1)
signal.Notify(c, os.Interrupt)
<-c // Wait for Ctrl+C
server.Shutdown(ctx)
```

### Timeouts and Context
Always use timeouts for network calls. A request that hangs forever can take down your whole system.
```go
ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
defer cancel()
```

### Why does this exist?
Production thinking exists to make systems observable and resilient.

### Why is it done this way?
Go encourages "Context propagation." By passing a `context.Context` through every layer of your app, you ensure that if a user cancels a request, all the work being done for that request (database queries, API calls) is cancelled immediately.

### Why does this matter in real systems?
Stability. A production system must be able to handle "noisy neighbors," network flakiness, and high load without crashing. It also must provide enough information (logs and metrics) so that when it does fail, you know why.

### Observability
- **Metrics:** Track how many requests per second, error rates, and latency.
- **Traces:** Follow a single request as it travels through multiple services.
- **Logs:** Detailed information for debugging specific issues.
