# PHASE 14 — Packages & Dependency Management

No man is an island, and no modern programmer writes everything from scratch. Dart uses `pub` to manage dependencies.

### `pubspec.yaml`
This is the heart of your project. It defines your app's name, version, and what libraries it needs.
```yaml
name: my_cool_app
dependencies:
  http: ^1.0.0
  path: ^1.8.0
```

### Semantic Versioning (SemVer)
- `^1.2.3` means "give me anything compatible with 1.2.3 (i.e., less than 2.0.0)."
- `1.2.3` means "give me exactly this version and nothing else."

### Why does this exist?
It exists to prevent "Dependency Hell," where two libraries need different versions of the same thing. `pub` has a very smart "solver" that tries to find a version of every library that satisfies everyone.

### Why is it done this way?
Dart keeps the dependencies in a central cache on your machine, not in a `node_modules` folder in every project. This saves gigabytes of space.

### Why dependency sprawl is still a problem
It’s too easy to add `dependencies`. Before you know it, your 100-line script depends on 50 different libraries written by strangers. Each one is a potential security risk and a maintenance burden. If a library has 3 followers and hasn't been updated since 2019, **don't use it**.

### How to keep projects sane
- Periodically run `dart pub outdated` to see what needs updating.
- Don't use a library for something you can write yourself in 10 lines of code.
- Read the source code of your dependencies. It’s the only way to know what you’re actually running.
