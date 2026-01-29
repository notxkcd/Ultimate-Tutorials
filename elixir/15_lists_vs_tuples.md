# Lists vs. Tuples: Choosing the Right Shape

In Elixir, we have two primary ways to group data: **Lists** and **Tuples**. At first glance, they look similar, but they are built very differently in memory.

## 1. Tuples
Tuples are written with curly braces: `{:ok, "Success"}`.
- **Memory:** They are stored contiguously (side-by-side) in memory.
- **Best for:** Small, fixed-size collections of data. Usually used to return results from functions (like `{:ok, value}` or `{:error, reason}`).
- **Performance:** Getting the size or an element by index is very fast (O(1)). But *modifying* a tuple is slow because the entire tuple must be copied to a new memory location.

## 2. Lists
Lists are written with square brackets: `[1, 2, 3]`.
- **Memory:** They are **Linked Lists**. Each item points to the next one.
- **Best for:** Collections of items that grow or shrink, or when you need to process items one by one.
- **Performance:** Getting the size or an item by index is slow (O(n)) because you have to walk through the whole list. However, adding an item to the *front* is nearly instant (O(1)).

## Why does this exist? (The Trade-off)

The choice between a list and a tuple is a choice between **Index-based access** and **Sequential processing**.

- If you have a fixed "package" of data, use a **Tuple**.
- If you have a "stream" of data, use a **List**.

## Why is it done this way? (The `[head | tail]` pattern)

Because lists are linked, we process them by taking the first item (the `head`) and the rest of the list (the `tail`).
```elixir
[head | tail] = [1, 2, 3]
# head is 1
# tail is [2, 3]
```
This is the most efficient way to work with data in Elixir. You take the head, do something, and recurse on the tail.

## Why does this matter in real systems?

A common mistake is trying to "append" to a list: `list ++ [new_item]`. 
In a linked list, to add to the end, the computer has to walk through every single item in the list first. If the list has 1,000,000 items, this is very slow.

Professional Elixir developers always **prepend** to the front: `[new_item | list]`. If they need the order preserved, they reverse the list at the very end.

---

### Reflection
Think about a "User" object with a name and an email. Would you use a tuple or a list? 
(Actually, we would likely use a **Map** or a **Struct**, which we will learn about next!) 
But between list and tuple, a tuple would be better: `{"Alice", "alice@example.com"}` because the number of fields is fixed and known.
