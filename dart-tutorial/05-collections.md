# PHASE 5 — Collections

Most of your time in programming is spent moving data from one list to another. Dart gives you three main tools for this: `List`, `Set`, and `Map`.

### List (The Array)
An ordered group of items.
```dart
var tools = ['Hammer', 'Saw', 'Wrench'];
tools.add('Drill');
print(tools[0]); // Hammer
```

### Set
An unordered group of **unique** items. Use this when you don't want duplicates.
```dart
var uniqueIds = {1, 2, 3, 3}; // The second '3' is ignored.
```

### Map
Key-value pairs. Think of it like a dictionary or a JSON object.
```dart
var ages = {
  'Luke': 30,
  'Bob': 25,
};
print(ages['Luke']); // 30
```

### Iteration and the "Spread" Operator
Dart has cool tricks for building collections.
```dart
var listA = [1, 2];
var listB = [0, ...listA, 3]; // [0, 1, 2, 3]
```

### Collection If and For
You can put logic **inside** the list definition.
```dart
var promoActive = true;
var nav = [
  'Home',
  'Furniture',
  if (promoActive) 'Outlet',
];
```

### Why does this exist?
Collections are how we organize data. `List` for order, `Set` for uniqueness, `Map` for lookups.

### Why is it done this way?
Dart’s collection literals (`[]`, `{}`) are very concise. It avoids the verbosity of older languages where you had to do `new ArrayList<String>()`. 

### Why this is annoying
Dart Maps are not as easy to use as JavaScript objects. In JS, you can do `obj.key`. In Dart, you **must** do `map['key']`. It feels clunky if you’re coming from the web.

### Why this is better than it looks
The "collection if" and "collection for" features are absolute magic when you're building UI or configuration objects. It lets you write declarative code that is still easy to read.
