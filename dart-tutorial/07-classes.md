# PHASE 7 — Classes & Objects

Dart is unapologetically object-oriented. Everything is an object, even numbers. If you hate classes, you’re going to have a hard time here.

### Basic Class
```dart
class Point {
  double x;
  double y;

  // Syntactic sugar constructor
  Point(this.x, this.y);
}
```

### Named Constructors
Dart doesn't have constructor overloading like Java. Instead, it has named constructors.
```dart
class Point {
  double x, y;
  Point(this.x, this.y);

  // Named constructor
  Point.origin()
      : x = 0,
        y = 0;
}
```

### Factory Constructors
Sometimes you don't want to create a **new** instance of a class, but return one from a cache, or return a subclass.
```dart
class Logger {
  static final Map<String, Logger> _cache = {};

  factory Logger(String name) {
    return _cache.putIfAbsent(name, () => Logger._internal(name));
  }

  Logger._internal(this.name);
  final String name;
}
```

### Getters and Setters
You don't need to write `getAge()` and `setAge()`. Dart has built-in syntax.
```dart
class Person {
  int _age = 0; // The '_' makes it private to the library.

  int get age => _age;
  set age(int value) {
    if (value > 0) _age = value;
  }
}
```

### Why does this exist?
Classes are the primary way to group data and behavior in Dart. 

### Why is it done this way?
The `this.field` constructor sugar exists because Google realized that 90% of constructors just assign arguments to fields. They saved us three lines of boilerplate per class.

### Why this is annoying
Dart is *strictly* OOP. You can't just have global variables or functions that aren't part of a library or class if you want to keep things organized. It can feel like overkill for simple tasks.

### Why other languages do this worse
In Java, you have to repeat the type three times just to instantiate a list. In Dart, between type inference and concise constructors, OOP feels much "lighter."
