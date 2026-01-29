# PHASE 2 — Syntax Basics

If you’ve seen C, Java, or JavaScript, you already know 80% of Dart syntax. It’s a "curly brace" language. It doesn’t try to be clever with indentation like Python or cryptic like Perl.

### The `main` function
Every Dart program starts here. No exceptions.
```dart
void main() {
  // Logic goes here
}
```

### Variables
Dart is statically typed, but it has type inference.
```dart
var name = 'Luke'; // Inferred as String
String officialName = 'Luke Smith'; // Explicitly typed
```
Use `var` when the type is obvious. Use explicit types when you want to be a professional.

### `final` vs `const`
This is where people get confused. 
- `final`: A variable that can only be set once. It’s initialized at runtime.
- `const`: A variable that is a compile-time constant. It must be known before the program even runs.

```dart
final time = DateTime.now(); // Fine, initialized when the code runs.
const gravity = 9.8; // Fine, known forever.
// const badTime = DateTime.now(); // Error! The compiler doesn't know "now".
```

### Why does this exist?
`const` exists for performance. If the compiler knows a value will never change, it can bake it directly into the binary, making your app faster and using less memory.

### Primitive Types
- `int`: Integers (e.g., `42`).
- `double`: Floating point numbers (e.g., `3.14`).
- `String`: UTF-16 strings. Use single quotes `'` because they are easier to type.
- `bool`: `true` or `false`.

### Null Safety (The Intro)
By default, variables in Dart cannot be `null`. 
```dart
int age = null; // Error!
int? nullableAge = null; // The '?' makes it nullable.
```
We will go deep into this later, but for now, just know that `null` is a conscious choice in Dart, not a default accident.

### Why is it done this way?
Dart 1.0 allowed `null` everywhere. It was a disaster. Google realized that "The Billion Dollar Mistake" (null references) was killing their productivity, so they rewrote the type system in Dart 2.0 to be "sound." It forces you to deal with the possibility of nothingness.

### Why should you care?
You care because "Sound Null Safety" means your program won't crash at 3 AM because a variable you thought was a String turned out to be `null`. The compiler catches it before you even ship the code.
