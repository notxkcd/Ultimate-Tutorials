# Testing with Confidence

In Phoenix, we don't just test to "check boxes." We test to **Document Behavior** and ensure that our boundaries (Contexts) stay strong.

## The Three Levels of Testing
1.  **Context Tests (`test/amethyst/blog_test.exs`):** Testing the "Brain." Fast and pure.
2.  **Controller/Conn Tests (`test/amethyst_web/controllers/page_controller_test.exs`):** Testing the "Skin." Checking that URLs return the right HTML.
3.  **LiveView Tests (`test/amethyst_web/live/counter_live_test.exs`):** Testing the "Interaction." Simulating clicks and typing.

## The Secret Weapon: DataCase & ConnCase
Phoenix provides "Cases" that handle the setup for you.
- `DataCase`: Automatically starts a database transaction and rolls it back after the test. Your test database stays clean!
- `ConnCase`: Provides a pre-configured `conn` for testing web routes.

## Why does this exist?
Testing exists to enable **Fearless Refactoring**. 
In a large Phoenix app, you might want to change how a post is stored. If you have solid Context tests, you can change the underlying code and know instantly if you broke any business rules.

## Why is it done this way? (Sandbox Mode)
Phoenix uses a "Database Sandbox." 
**Why?** Because we run tests in **parallel**. On a 16-core machine, Phoenix will run 16 tests at the exact same time. The Sandbox ensures that Test A doesn't see the data being written by Test B, even though they are talking to the same database.

## Why does this matter in real systems?
In real-world development, a slow test suite is a dead test suite. 
By making tests parallel and providing easy-to-use "Cases," Phoenix ensures that even a massive application can have a test suite that runs in seconds. This encourages developers to write tests as they go, leading to much more stable production systems.

---

### Reflection
A common mistake is trying to test everything through the browser (Integration tests). 
Follow the **Testing Pyramid**: 
- 70% Context Tests (Fast/Cheap)
- 20% Controller Tests (Medium)
- 10% LiveView/Browser Tests (Slower/Expensive)
This keeps your test suite fast and your feedback loop tight.
