# Real-time Feedback Loops: Forms

Forms are where LiveView truly shines. By combining **Ecto Changesets** with **LiveView Events**, we can create forms that feel "alive."

## The Flow of a LiveView Form
1.  **Mount:** Create an empty changeset.
2.  **phx-change:** Every time the user types, send the data to the server.
3.  **Validate:** Run the data through the changeset. If there are errors, update the UI instantly.
4.  **phx-submit:** When the user is done, save the data.

File: `lib/lumina_web/live/user_live.ex`

```elixir
def mount(_params, _session, socket) do
  changeset = Accounts.change_user(%User{})
  {:ok, assign(socket, :form, to_form(changeset))}
end

def handle_event("validate", %{"user" => params}, socket) do
  changeset = 
    %User{}
    |> Accounts.change_user(params)
    |> Map.put(:action, :validate) # Tells Phoenix to show errors
    
  {:noreply, assign(socket, :form, to_form(changeset))}
end
```

## Why does this exist?
This exists to eliminate the **"Submit and Pray"** workflow. 
By validating as the user types, you guide them toward a successful submission. This reduces user frustration and increases conversion rates.

## Why is it done this way? (The `to_form` Helper)
The `to_form` helper takes an Ecto Changeset and turns it into a structure that Phoenix HTML helpers can understand. 
**Why?** Because it bundles the data, the errors, and the metadata (like "has this field been touched yet?") into a single, convenient package.

## Why does this matter in real systems?
In real systems, **Data Quality** is the priority. 
LiveView forms make it nearly impossible for a user to submit "bad" data. Because the same Ecto rules are used for both the real-time validation and the final save, you are guaranteed that if the form says it's valid, it *actually* is.

---

### Reflection
Notice the `Map.put(:action, :validate)`. 
By default, Ecto changesets don't show errors on empty fields (you don't want to yell at a user before they start typing!). Setting the action to `:validate` tells the UI: "Okay, the user is interacting now, show them what's wrong."
