# Layouts & Assigns

When you render a page in Phoenix, you aren't just rendering one file. You are rendering a "Stack" of files.

## The Layout Stack
1.  **Root Layout (`root.html.heex`):** The very outer shell. It contains the `<html>`, `<head>`, and `<body>` tags. This is where you put your CSS and JS links.
2.  **App Layout (`app.html.heex`):** The inner shell. This usually contains your navigation bar and footer.
3.  **Your Template (`home.html.heex`):** The content of the specific page.

## Data Flow: The `@` Assigns
Data travels from the Controller to the Template via the `assigns` map.

```elixir
# Controller
render(conn, :home, user_name: "Alice")
```
Inside the template, you access it as `@user_name`.

## Why does this exist?
Layouts exist to **Reduce Duplication**. 
You don't want to copy your `<head>` tag and navigation bar into every single page of your application. Layouts allow you to define the "Frame" once and only swap out the "Picture" (the page content).

## Why is it done this way? (The Root vs. App Distinction)
Phoenix splits the layout into `root` and `app`. 
**Why?** Because **LiveView** works by updating only the `app` part of the page. By keeping the `root` layout separate, Phoenix can keep your page "alive" without re-loading the entire HTML document every time a piece of data changes.

## Why does this matter in real systems?
In a real-world app, you might have different layouts for different users. 
- An `/admin` section might use an `admin.html.heex` layout.
- A `/public` section might use a `marketing.html.heex` layout.
Phoenix makes it easy to switch layouts in the Router or the Controller, ensuring that your code stays organized even as your UI needs grow.

---

### Reflection
Think of `@inner_content`. This is a special assign used inside layouts. It tells Phoenix: "Put the specific page content right here." It is the "Hole" in the frame where the picture goes.
