# Live Patch vs. Live Redirect

In a LiveView app, we don't want to "reload the page" just to change a filter or open a modal. We use **Live Navigation**.

## 1. `live_patch` (The Update)
Use this when you are staying within the **same LiveView module**.
- It updates the URL in the browser.
- It calls `handle_params/3` in your LiveView.
- It **does not** remount the process.
- **Why?** It is incredibly fast. It's like changing the state of the page without losing your scroll position or your focus.

## 2. `live_redirect` (The Move)
Use this when you are moving to a **different LiveView module**.
- It shuts down the current LiveView process.
- It starts a brand new LiveView process.
- It updates the URL.
- **Why?** It ensures that each page has a "Clean Slate" and doesn't carry baggage from the previous page.

## Why does this exist?
Navigation exists to keep the **URL in sync with the UI**. 
If a user filters a list of products, the URL should change to `/products?category=shoes`. This allows the user to copy the link, send it to a friend, and have that friend see the exact same filtered list.

## Why is it done this way? (Handle Params)
`handle_params/3` is a special lifecycle hook. 
It is called after `mount` and every time a `live_patch` happens. 
**Why?** It is the "Single Source of Truth" for any state that comes from the URL.

## Why does this matter in real systems?
In real systems, the **"Back Button"** is a critical feature. 
Because LiveView uses the browser's `History API`, the back and forward buttons work perfectly. You get the benefits of a "Single Page App" (speed, no reloads) with the reliability of a traditional website.

---

### Reflection
A professional developer always asks: "Should this state be in the URL?" 
If it's something a user might want to bookmark or share (like a search query or a page number), use `live_patch`. If it's temporary (like a toggle switch), keep it in the socket assigns.
