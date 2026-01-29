# PHASE 10 — Error Handling

Errors happen. Users put text in number fields. Files don't exist. Servers go down. If your code doesn't handle these, it’s bad code.

### Exceptions
Dart provides the standard `try`, `catch`, and `finally` blocks.
```dart
try {
  var result = 10 ~/ 0; // Integer division by zero
} on UnsupportedError {
  print('Can\'t divide by zero, genius.');
} catch (e) {
  print('Something else went wrong: $e');
} finally {
  print('This runs no matter what.');
}
```

### Throwing
You can throw anything in Dart (even a String, though you shouldn't).
```dart
void setAge(int age) {
  if (age < 0) {
    throw Exception('Age cannot be negative');
  }
}
```

### Why does this exist?
Exceptions exist to handle "exceptional" circumstances. They allow you to separate your "happy path" logic from your "everything is on fire" logic.

### Why is it done this way?
Dart uses `on` to catch specific types of errors and `catch` for the actual error object. This is cleaner than Java, where you have to catch everything and then check the type manually.

### Why this is annoying
Dart doesn't have "checked exceptions" like Java. This means a function doesn't *have* to tell you that it might throw an error. You have to read the documentation or the source code. If you forget to wrap a risky call in a `try-catch`, your program just dies.

### When exceptions are lazy design
Don't use exceptions for things that aren't exceptional. If you're checking if a user is logged in, use a boolean or an enum. Don't throw an `UnauthenticatedException` just to control the flow of your app. That’s slow and hard to read.
