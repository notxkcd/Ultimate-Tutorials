# PHASE 8 — Inheritance & Composition

You have your classes. Now, how do they talk to each other? Dart uses `extends`, `implements`, and `with`.

### `extends` (Inheritance)
Standard subclassing.
```dart
class Animal {
  void breathe() => print('Breathing...');
}

class Dog extends Animal {
  void bark() => print('Woof!');
}
```

### `mixins` (The `with` keyword)
Mixins are a way of reusing a class’s code in multiple class hierarchies without doing full inheritance.
```dart
mixin Flyer {
  void fly() => print('I am flying!');
}

class Bird extends Animal with Flyer {}
```

### Why does this exist?
Multiple inheritance (like in C++) is a mess. It creates the "Diamond Problem" where the compiler doesn't know which parent's method to use. Mixins solve this by providing a clean way to share behavior without the complexity of multiple inheritance.

### Why is it done this way?
Dart restricts you to single inheritance (`extends`) but gives you unlimited mixins. It's a compromise that keeps the class tree easy to understand while still being flexible.

### Why this is annoying
People often use mixins when they should use composition (putting an object inside another object). If you find yourself with a class that has 10 mixins (`class MyClass with A, B, C, D...`), you’ve created a monster that is impossible to debug.

### When mixins are abused
Don't use a mixin just to "hide" code. A mixin should represent a specific capability (like `Searchable`, `Cacheable`, `Flyer`). If it’s just a random pile of helper functions, it’s not a mixin; it’s a mistake.
