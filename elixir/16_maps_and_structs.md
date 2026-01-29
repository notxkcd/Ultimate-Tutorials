# Maps & Structs: Organizing Data

As your data gets more complex, tuples and lists aren't enough. You need to be able to label your data. This is where **Maps** and **Structs** come in.

## 1. Maps (The General Store)
A Map is a collection of key-value pairs. 
```elixir
user = %{"name" => "Alice", "age" => 30}
user["name"] # "Alice"
```
You can also use atoms as keys, which is very common in Elixir:
```elixir
user = %{name: "Alice", age: 30}
user.name # "Alice" (Dot notation only works for atom keys)
```

## 2. Structs (The Blueprints)
A Struct is a Map with "rules." It ensures that your data has specific keys and provides default values. It is defined inside a module.

```elixir
defmodule User do
  defstruct name: "Guest", age: 0
end
```
Now you can create a user like this:
```elixir
user = %User{name: "Alice"}
# Result: %User{name: "Alice", age: 0}
```

## Why does this exist?

Maps are flexible. You can add any key at any time. This is great for data coming from an external API.

Structs are for **internal consistency**. They tell the developer (and the compiler): "This piece of data represents a User, and a User *must* have these specific fields."

## Why is it done this way?

Structs provide **Compile-time safety**. If you try to create a `%User{}` with a key that isn't in the `defstruct` list, Elixir will throw an error immediately. Maps won't do that—they'll just let you add whatever you want.

Also, pattern matching with Structs is very powerful:
```elixir
def greet(%User{name: name}), do: "Hello, #{name}"
```
This function will *only* accept a `User` struct. If you pass it a plain Map, it will fail to match.

## Why does this matter in real systems?

In a large Elixir codebase, you might have hundreds of different types of data. Using Structs allows you to be certain about the "shape" of the data flowing through your system. It acts as "living documentation" that the computer enforces.

---

### Reflection
How do you update a Map or Struct? Remember, you can't change the original! 
You use the "pipe-update" syntax:
```elixir
new_user = %{user | age: 31}
```
This creates a **new** user with the age updated, while sharing all the other data with the original `user`. This is another example of efficient Structural Sharing.
