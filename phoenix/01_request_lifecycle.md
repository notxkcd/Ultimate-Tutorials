# High-Level Request Lifecycle

To master Phoenix, you must follow the path of a single request from the moment it hits the server until the moment the response is sent back to the browser.

## The Mental Model: "The Airport"

Imagine a traveler (the **Request**) arriving at an airport.

1.  **The Endpoint:** The runway. This is where the request first touches down. It handles the low-level details like SSL/TLS and security.
2.  **The Router:** The information desk. The request says, "I want to go to /profile." The router looks at its map and says, "Go to Gate 5 (The ProfileController)."
3.  **The Pipeline:** The security checkpoints. Before the request can reach the gate, it must pass through "Plugs." One plug checks if the traveler has a valid passport (Session/Auth). Another checks if they speak the right language (Locale).
4.  **The Controller:** The gate agent. They coordinate the next steps. They don't do the heavy lifting themselves; they call for help.
5.  **The Context:** The specialized services. If the gate agent needs to check a baggage record, they call the "Accounts" service. This is where your **Business Logic** lives.
6.  **The View/Template:** The departure lounge. The data is formatted into a beautiful, readable layout (HTML or JSON) and handed back to the traveler to take home.

## Why does this exist?
This separation of concerns exists to prevent "Spaghetti Code." By defining a clear path, Phoenix ensures that your routing logic doesn't leak into your database logic, and your HTML logic doesn't leak into your authentication logic.

## Why is it done this way?
Phoenix uses **Plug**. A Plug is just a function that takes a "connection" (`conn`), modifies it slightly, and returns it. The entire lifecycle—from the Endpoint to the Controller—is just a series of Plugs linked together.

## Why does this matter in real systems?
In a large system, you often need to change things. 
- Need to add a "Maintenance Mode"? You just add a Plug in the Router. 
- Need to change how passwords are hashed? You only change the Context.
The request lifecycle is modular, meaning you can swap out parts of your "airport" without shutting down the whole facility.

---

### Reflection
Notice how the "Controller" is just a coordinator. It shouldn't know *how* to save a user to the database; it should only know *who* to ask to do it. This "Delegation" is the secret to maintainable Phoenix apps.
