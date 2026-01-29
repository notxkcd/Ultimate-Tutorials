# PHASE 4 — Functions

Functions are where things actually happen. In Dart, functions are "first-class objects," meaning you can pass them around like variables.

### Basic Definition
```dart
int add(int a, int b) {
  return a + b;
}
```

### Arrow Functions
For one-liners, don't waste lines on curly braces.
```dart
int multiply(int a, int b) => a * b;
```

### Named Parameters
This is one of Dart's best features. Instead of remembering the order of 5 different arguments, you name them.
```dart
void createUser({String name, int age}) {
  print('Name: $name, Age: $age');
}

// Call it like this:
createUser(age: 30, name: 'Luke');
```
Named parameters are optional by default. If they are required, you use the `required` keyword:
```dart
void createUser({required String name, int age}) { ... }
```

### Optional Positional Parameters
If you want optional parameters but don't want to name them, use square brackets.
```dart
void log(String msg, [String? prefix]) {
  print('${prefix ?? "LOG"}: $msg');
}
```

### Why does this exist?
Named parameters exist because human brains are bad at remembering that `draw(true, false, true, 10)` means `draw(visible, border, shadow, thickness)`. 

### Why is it done this way?
Named parameters make code "self-documenting." When you see `createUser(name: 'Luke')`, you know exactly what that string is for without looking at the function definition.

### Why this is annoying
Dart doesn't let you mix named and optional positional parameters in the same function. It’s one or the other. Also, developers tend to over-use named parameters, leading to massive function calls that look like a config file.

### Why should you care?
In a large codebase, named parameters are a lifesaver. They make refactoring easier because you can add new parameters without breaking existing calls (as long as they are optional).
