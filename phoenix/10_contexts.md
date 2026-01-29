# Contexts: Designing Boundaries

We have arrived at the most critical architectural concept in Phoenix: **Contexts**.

A Context is simply a module that groups related functionality together. It is the "Public API" for a specific part of your business logic.

## The Example: A Blogging System
Instead of having a `PostController` talk directly to the database, we create a **Context** called `Blog`.

File: `lib/amethyst/blog.ex` (The Context)

```elixir
defmodule Amethyst.Blog do
  # This is the ONLY place that should know about the database
  alias Amethyst.Repo
  alias Amethyst.Blog.Post

  def list_posts do
    Repo.all(Post)
  end

  def get_post!(id), do: Repo.get!(Post, id)

  def create_post(attrs \\ %{}) do
    %Post{}
    |> Post.changeset(attrs)
    |> Repo.insert()
  end
end
```

## Why does this exist?
Contexts exist to prevent **Leaky Abstractions**.
Your web layer (the controller) shouldn't care *how* a post is saved. It should only care that it can call `Blog.create_post(attrs)`.

## Why is it done this way? (The "Boundary" Rule)
In many frameworks, models are "Global." Any part of your app can reach into the database and change anything. This leads to "Spaghetti Code" where a small change in one place breaks five other things.
In Phoenix, we treat a Context as a **Boundary**. The Controller talks to the Context. The Context talks to the Database.

## Why does this matter in real systems?
Imagine you decide to switch from PostgreSQL to a 3rd party API for your blog posts.
- **Without Contexts:** You have to change every controller, every template, and every test that touched the `Post` model.
- **With Contexts:** You only change the functions inside `Amethyst.Blog`. The rest of your app doesn't even know the database was swapped out.

Contexts make your application **Refactorable**.

---

### Reflection
A Context is like a "Department" in a company. If you need to order a new computer, you go to the "IT Department." You don't care who they call or which website they use; you just want your computer. In Phoenix, `Blog` is your IT Department.

```