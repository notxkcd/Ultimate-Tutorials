# Phase 11: Professional Architecture

Vanguard is built as a "Monolithic" application with "Service-Oriented" boundaries.

## Architectural Summary
- **Vanguard (Core):** Contexts (`Accounts`, `Content`, `Engagement`, `Billing`) define clear domain boundaries.
- **VanguardWeb (Web):** LiveViews and Components handle the UI without mixing with business logic.
- **Data (Postgres):** Ecto manages persistence with strict constraints and UUIDs.

## Scaling Strategy
1. **Vertical Scaling:** The BEAM automatically uses all available CPU cores.
2. **Horizontal Scaling:** Phoenix PubSub allows multiple servers to sync watch progress and notifications in real-time.
3. **Context Splitting:** If the library grows too large, the `Content` context can be extracted into a separate Elixir "Umbrella" application or a microservice.

### Why does this exist?
This architecture exists to balance **Developer Velocity** with **Long-term Maintainability**.

### Why is it done this way?
We chose a Monolith-First approach. 
**Why?** Because it is faster to deploy and easier to test. Most apps never need microservices; they just need well-defined boundaries.

### Why does this matter in real systems?
A system with clean boundaries is a "Joy to Maintain." New developers can learn one context at a time without needing to understand the entire codebase. Vanguard is built to live for decades.
