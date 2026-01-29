# Changesets & Constraints

The **Changeset** is one of Elixir's most brilliant inventions. It is a way to track the transformation of data and any errors that occur along the way.

## The Changeset Function
Inside our `Post` module, we define how data is allowed to change:

File: `lib/amethyst/blog/post.ex`

```elixir
def changeset(post, attrs) do
  post
  |> cast(attrs, [:title, :body])      # 1. Allow only these fields
  |> validate_required([:title, :body]) # 2. These must be present
  |> validate_length(:title, min: 3)    # 3. Business rules
end
```

## Why does this exist?
Changesets exist to solve the **"What went wrong?"** problem. 
Instead of just failing with a generic database error, a Changeset keeps a detailed list of exactly which field failed and why. It allows you to build beautiful forms that show specific error messages to users.

## Why is it done this way? (Data Purity)
A Changeset is a **Pipeline**. 
It starts with an empty struct, applies some changes, validates them, and only *then* do you try to put it in the database. This means your database logic never has to deal with "dirty" or "invalid" data.

## Why does this matter in real systems?
In real systems, you often have different rules for the same data.
- A "User" might need a password when they **Register**.
- A "User" might *not* need a password when they **Update their profile**.

With Ecto, you don't have "Global Validations." You can have multiple changeset functions: `registration_changeset` and `profile_changeset`. This allows your business rules to be flexible and context-aware.

---

### Reflection
Look at the `cast/3` function. It acts as a "Filter." Even if a hacker sends 100 extra fields in a form, `cast` will ignore them and only let through the ones you explicitly allowed. This is security by design.
