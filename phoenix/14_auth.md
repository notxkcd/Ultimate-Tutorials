# Secure Identity Management

Authentication is one of the few places where you *should* use a generator. Phoenix provides `mix phx.gen.auth`, which creates a complete, secure authentication system.

## The Architectural Rules of Auth
1.  **Auth is a Context:** Authentication logic belongs in the Core (`lib/amethyst/accounts.ex`), not in the controllers.
2.  **Auth is a Plug:** Checking if a user is logged in belongs in the Router as a pipeline of Plugs.

## Why does this exist?
Authentication is the "Front Door" of your application. 
It must be incredibly secure, but it also must be **Invisible** to the rest of your business logic. By making it a Context, we ensure that our "Blogging" logic never has to know *how* a user was authenticated—it just knows *who* the user is.

## Why is it done this way? (Generator vs. Library)
Phoenix generates the code for authentication into your project instead of hiding it in a library.
**Why?** Because every app has different auth needs.
- Some need 2-factor authentication.
- Some need Social Login (Google/GitHub).
- Some need strict password rotation.
If the code is in your project, you can easily add these features. If it were in a library, you'd be "fighting" the framework.

## Why does this matter in real systems?
In real systems, you need to be able to **Revoke Sessions**. 
The authentication system created by Phoenix uses a "Tokens" table in the database. This allows you to remotely log out a user from all devices if their account is compromised. This level of security is standard in Phoenix but often a complex "add-on" in other frameworks.

---

### Reflection
When you run `mix phx.gen.auth Accounts User users`, look at the `UserToken` schema. Notice how it separates "Session" tokens from "Password Reset" tokens. This separation is key to a secure architecture.
