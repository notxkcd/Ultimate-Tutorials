# PHASE 15 — Testing

Most testing suites are a waste of time. They test things that are obvious or things that never break. Good testing focuses on logic that is complex or prone to regression.

### Unit Testing
Dart has a first-party `test` package.
```dart
import 'package:test/test.dart';

void main() {
  test('Add function should work', () {
    expect(add(2, 2), equals(4));
  });
}
```

### What to test
- Mathematical calculations.
- Data parsing logic.
- Edge cases (nulls, empty lists, extreme values).

### What not to test
- The framework (don't test if Dart's `List.add` works).
- The UI (unless you have a very good reason).
- Things that are already covered by the type system.

### Why does this exist?
Testing exists to give you confidence when you change your code. If you refactor a core algorithm and the tests still pass, you probably didn't break anything.

### Why is it done this way?
The `test` package is integrated into the Dart SDK. You run it with `dart test`. No third-party runners required.

### Why most test suites are useless
Developers often write tests to hit a "Code Coverage" percentage required by their corporate overlords. This leads to "garbage tests" that don't actually find bugs. One thoughtful test for a complex edge case is worth 100 tests for "is the name string correctly assigned."

### Why should you care?
Because debugging is the most expensive part of programming. A few minutes spent writing a test today saves you hours of head-scratching next month.
