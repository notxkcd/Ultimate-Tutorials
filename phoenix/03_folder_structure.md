# Folder Structure & Responsibilities

The most important thing to understand in a Phoenix project is the separation between your **Business Logic** and your **Web Interface**.

## The Top-Level View
```text
amethyst/
├── assets/       # CSS, JS, and images
├── config/       # Environment-specific settings
├── lib/          # THE CORE: Where your code lives
│   ├── amethyst/     # The "Logic" (Contexts, Database)
│   └── amethyst_web/ # The "Interface" (Controllers, Templates)
├── priv/         # Database migrations and static assets
└── test/         # Your test suite
```

## The "Lib" Split (Very Important)
This is where beginners often get confused. Phoenix separates your app into two main directories inside `lib/`:

### 1. `lib/amethyst` (The Core)
This is the "Brain." It should know about the database, business rules, and data validation. It **should not** know anything about the web. It doesn't know about JSON, HTML, or Cookies.

### 2. `lib/amethyst_web` (The Interface)
This is the "Skin." It handles HTTP requests, parses parameters, and renders responses. It calls functions in the Core to get work done.

## Why does this exist?
This split exists to make your code **portable**. 
Imagine in two years you want to add a mobile app or a Slack bot. If your logic is buried inside your Controllers (the web), you'll have to rewrite it. If your logic is in the Core, your new Slack bot can just call the same functions as your website.

## Why is it done this way?
Phoenix encourages **Domain-Driven Design**. By giving the "Core" its own space, it forces you to think about your business as a set of services rather than just a set of web pages.

## Why does this matter in real systems?
In large systems, the "Web" part changes constantly (new designs, new APIs). The "Business" part (how you calculate a price, how you register a user) changes slowly. By separating them, you can change your UI without the risk of breaking your core business logic.

---

### Reflection
Look at `lib/amethyst_web.ex`. This file is a "Macro" that imports common tools into your controllers and views. It’s the "glue" that makes the web interface feel cohesive.
