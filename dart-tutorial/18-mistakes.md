# PHASE 18 — Common Mistakes

Even "expert" developers fall into these traps. Don't be one of them.

### 1. Overusing Classes
Just because everything *can* be a class doesn't mean it *should*. If you just need a helper function, put it in a file and import it. Don't make a `MathUtils` class with 50 static methods. Dart is not Java.

### 2. Overengineering Async
Newcomers love `async`. They put it on every function.
```dart
// BAD
Future<int> add(int a, int b) async {
  return a + b;
}
```
If you aren't actually `await`-ing anything, don't make it async. It adds unnecessary overhead to the event loop.

### 3. Fighting Null Safety
Using the `!` operator everywhere because you're too lazy to handle the null case.
```dart
// BAD
print(user!.name!); 
```
Every time you use `!`, you are inviting a crash. Use `??` or proper `if` checks.

### 4. Java-in-Dart Syntax
Writing `getVariable()` and `setVariable()` instead of using getters and setters. Or using `final String name` when `final name` would have been inferred correctly. Keep it clean.

### 5. Nesting Hell
This is more common in Flutter, but it happens in Dart too. If your code is indented 10 levels deep, it's time to break it into smaller functions.

### Why does this exist?
Mistakes happen because people learn by analogy. They try to write Python in Dart, or Java in Dart. 

### Why should you care?
Avoiding these mistakes makes your code faster, more readable, and easier to maintain. Boring, standard code is better than "clever" code that only you understand.
