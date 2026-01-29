# Thinking in Transformations

We have reached a milestone. You have the syntax, the data structures, and the functional mindset. Now we must tie it all together into a philosophy of problem-solving.

Expert Elixir programmers don't think in "steps" or "objects." They think in **Transformations**.

## The Formula: Data -> Transform -> Data

When faced with a problem, don't ask: *"How do I do this?"*
Ask: *"What is my input data, and what is the output I want?"*

### Example: A News Aggregator
**Input:** A list of raw articles from an API.
**Goal:** A list of titles, sorted by date, with all-caps words removed.

**The Transformation Thinking:**
1. **Raw Articles**
2. `|>` Filter out articles without dates.
3. `|>` Map each article to just its title and date.
4. `|>` Sort by date.
5. `|>` Transform titles to remove all-caps words.
6. **Final List**

## Why does this exist?

Thinking in transformations makes your code **Modular**. 
Each step in that pipeline is a small, independent function. You can test each step individually. You can swap step 3 for a different sorting algorithm without touching step 2 or step 4.

## Why is it done this way? (The "Data First" Rule)

In many languages, logic is hidden inside classes. You have to instantiate a `UserProcessor` and call `processor.run()`. 
In Elixir, **Data is transparent**. 
By keeping logic in functions that transform plain data (Maps, Lists, Structs), you make your system "observable." You can stop the pipeline at any point and look at the data to see exactly what is happening.

## Why does this matter in real systems?

As systems grow, they become "tangled." One class depends on another class, which depends on a database.
Elixir's transformation-based design discourages this "tangling." Because functions only care about the data they receive, they are naturally decoupled from the rest of the system. 

This is why Elixir codebases are often much easier to refactor and maintain over many years than equivalent OOP codebases.

---

### Reflection
Take a simple task: "Calculating a shopping cart total including 10% tax and $5 shipping." 
Try to write out the steps as a series of `Data -> Transform` steps. 
`Cart -> Get Subtotal -> Apply Tax -> Add Shipping -> Final Total`. 

---

**End of Phase 4.** You have mastered the "Functional" half of Elixir. But Elixir is more than just a functional language—it is a **Concurrent** language. In Phase 5, we will dive into the world of Processes and the BEAM philosophy.
