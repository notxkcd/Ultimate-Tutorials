# Ecto: The Database Wrapper

Ecto is not an ORM (Object-Relational Mapper). It is a **Data Mapper**. 

In an ORM (like ActiveRecord), an "Object" represents a row in the database. In Ecto, **Data** and **Queries** are separate.

## The Four Pillars of Ecto
1.  **Repo:** The bridge to the database.
2.  **Schema:** The map of a database table to an Elixir struct.
3.  **Query:** The way we ask the database for data.
4.  **Changeset:** The way we validate data before it goes in.

## The Schema
File: `lib/amethyst/blog/post.ex`

```elixir
defmodule Amethyst.Blog.Post do
  use Ecto.Schema
  import Ecto.Changeset

  schema "posts" do
    field :title, :string
    field :body, :string
    field :views, :integer, default: 0

    timestamps() # Adds inserted_at and updated_at
  end
end
```

## Why does this exist?
Ecto exists to provide **Explicitness**. 
In an ORM, things often happen "automagically" in the background (like lazy loading). This can cause "N+1 query" performance issues that are hard to track down. Ecto forces you to be explicit about every database interaction.

## Why is it done this way? (Pure Data)
Because Ecto results are just **Plain Elixir Structs**, they don't have hidden "save" or "delete" methods attached to them. This makes them much safer to pass around your application. You never have to worry about a "Model" accidentally updating the database when you weren't looking.

## Why does this matter in real systems?
In large systems, the database is often the bottleneck. 
Ecto's design encourages you to write efficient SQL and to think about your data structures upfront. It prevents the "Accidental Complexity" that often comes with object-oriented database libraries.

---

### Reflection
Think about the separation between the `Repo` (the database) and the `Post` (the data). In Ecto, the data doesn't "know" about the database. This is a fundamental shift that leads to much more reliable code.
