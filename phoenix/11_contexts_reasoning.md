# Contexts vs. Services

You might have used the "Service Pattern" in Rails or Node.js. Contexts are similar, but with a stricter focus on **Data Ownership**.

## The Data Ownership Rule
In a well-designed Phoenix app, only the `Blog` context should ever touch the `posts` table. If another part of the app (like `Accounts`) needs to know something about posts, it must ask the `Blog` context.

## Designing Good Contexts
A good context name is a **Noun** (e.g., `Accounts`, `Catalog`, `Shipping`).
If you find your context is called `PostManager` or `DataService`, you might be thinking too much like a "Programmer" and not enough like a "Business Owner."

## Why does this exist?
This strictness exists to manage **Complexity**. 
As a project grows from 1,000 lines to 100,000 lines, the biggest problem is "Coupling" (everything depending on everything else). Contexts force you to define clear "Communication Channels" between different parts of your system.

## Why is it done this way? (Predictable Testing)
Contexts make testing much easier. 
Because all the logic for "Blogging" is in one file, you can write a test that checks every possible blogging scenario without ever needing to start a web server or simulate a browser.

## Why does this matter in real systems?
In real systems, you often have **Side Effects**. 
When a post is created, you might want to:
1. Save to the database.
2. Notify followers.
3. Update a search index.

If this logic is in the `Blog.create_post` function, it happens every time a post is created—whether it comes from the website, a mobile app, or a background job. By putting this in the Context, you ensure your business rules are always followed.

---

### Reflection
A common mistake is making one giant context called `App`. This defeats the purpose. Try to find the natural "Silos" in your business. If two groups of data don't often interact, they belong in different contexts.
