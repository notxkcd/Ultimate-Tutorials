# HEEx & Components

Phoenix uses a template language called **HEEx** (HTML + Enumerable Elixir). It looks like HTML, but it has superpowers.

## The Syntax
HEEx files usually have the `.html.heex` extension. 

File: `lib/amethyst_web/controllers/page_html/home.html.heex`

```html
<section>
  <h1 class="text-2xl font-bold">Welcome, <%= @message %>!</h1>
  
  <ul>
    <%= for item <- ["Apple", "Banana", "Cherry"] do %>
      <li><%= item %></li>
    <% end %>
  </ul>
</section>
```

- `<%= ... %>`: Executes Elixir code and **outputs** the result.
- `<% ... %>`: Executes Elixir code but **does not output** anything (used for loops and logic).
- `@message`: An "Assign." This is how you access data passed from the controller.

## Why does this exist?
HEEx exists to provide **Compile-time validation**. 
Unlike traditional templates (like EJS or ERB), HEEx understands the structure of your HTML. If you forget to close a `</div>` tag, Phoenix will tell you **while you are writing the code**, not when the user visits the page.

## Why is it done this way? (Security by Default)
HEEx automatically **escapes** all output. 
**Why?** To prevent Cross-Site Scripting (XSS) attacks. If a user tries to set their name to `<script>alert('hacked')</script>`, HEEx will render it as plain text instead of executing the script. You have to go out of your way to render "raw" HTML.

## Why does this matter in real systems?
In large systems, templates can become messy. HEEx encourages the use of **Components**. You can create small, reusable pieces of UI:
```html
<.button_primary color="blue">Click Me</.button_primary>
```
This makes your UI consistent and much easier to maintain. Instead of changing every button in your app, you just change the `button_primary` component.

---

### Reflection
Notice the dot in `<.button_primary>`. This tells HEEx it's a function component. In modern Phoenix, we treat our UI as a series of small, pure functions that take data and return HTML.
