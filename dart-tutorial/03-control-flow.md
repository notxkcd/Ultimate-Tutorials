# PHASE 3 — Control Flow

Dart’s control flow is the bread and butter of the imperative world. It’s exactly what you expect, which is both its strength and its boredom.

### `if` / `else`
Standard stuff. No surprises here.
```dart
if (age > 18) {
  print('Adult');
} else if (age > 13) {
  print('Teen');
} else {
  print('Child');
}
```

### Loops: `for` and `while`
The `for` loop comes in two flavors: the "C-style" and the "for-in."
```dart
// C-style (use only if you need the index)
for (var i = 0; i < 5; i++) {
  print(i);
}

// for-in (cleaner, use this 90% of the time)
var tools = ['Hammer', 'Saw', 'Wrench'];
for (var tool in tools) {
  print(tool);
}

// while
while (isHungry) {
  eat();
}
```

### `switch` and `break`
Dart’s `switch` is traditional. You need `break` to avoid falling through to the next case (unless the case is empty).
```dart
var status = 'OPEN';
switch (status) {
  case 'CLOSED':
    print('Go away');
    break;
  case 'OPEN':
    print('Come in');
    break;
  default:
    print('Unknown');
}
```

### Why does this exist?
Control flow is how we tell the computer to make decisions. Dart keeps it traditional because developers don't want to relearn how an `if` statement works every time they switch languages.

### Why is it done this way?
It mimics Java and C++ because Google wanted to court those developers. It’s familiar, it’s readable, and it’s hard to mess up.

### Why this is annoying
The requirement for `break` in `switch` statements is a relic of the past that causes bugs when you forget it. Some modern languages do this better by making non-fallthrough the default, but Dart sticks to the "legacy" way for familiarity.

### Why other languages do this worse
JavaScript has "truthy" and "falsy" values (e.g., `if (1)` is true). Dart is strict: `if` conditions **must** be booleans. No `if (obj)` to check for null. This prevents a huge category of "oops" bugs.
