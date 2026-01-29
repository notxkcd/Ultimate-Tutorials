# PHASE 9 — Interfaces & Abstract Classes

In many languages, an `interface` is a special keyword. In Dart, every class is implicitly an interface.

### Abstract Classes
Use these when you want to define a "template" but you don't want anyone to create an instance of the base class.
```dart
abstract class Shape {
  double get area; // No implementation
}

class Circle extends Shape {
  double radius;
  Circle(this.radius);

  @override
  double get area => 3.14 * radius * radius;
}
```

### Implicit Interfaces
You can "implement" any class. This means you must provide all the methods and fields of that class, but you don't inherit any of its code.
```dart
class Person {
  void greet() => print('Hello');
}

class Impostor implements Person {
  @override
  void greet() => print('I am a fake person');
}
```

### Why does this exist?
Abstract classes exist to define a contract. If I tell the program I need a `Shape`, I don't care if it's a `Circle` or a `Square`, as long as it has an `area`.

### Why is it done this way?
Dart avoids the `interface` keyword to keep the language surface area small. If every class is already an interface, why add more keywords?

### Why this is annoying
It can be confusing for newcomers. You see someone `implements` a normal class and you wonder why they didn't just `extends` it. The difference is subtle but important: `extends` shares code; `implements` only shares the "shape" of the class.

### Tradeoffs of this design
The tradeoff is clarity vs. minimalism. Dart chose minimalism. You have to look at the code to see if a class is intended to be used as an interface or a base class. Usually, we use `abstract` classes for things intended to be interfaces.
