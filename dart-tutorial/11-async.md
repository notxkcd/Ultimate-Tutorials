# PHASE 11 — Async & Concurrency

Dart is single-threaded, but it’s "asynchronous." This means it can do things like wait for a server response without freezing the entire program. It uses an **Event Loop**.

### Futures
A `Future` is a promise that you will get a value later.
```dart
Future<String> fetchNews() {
  return Future.delayed(Duration(seconds: 2), () => 'The sun is still hot.');
}
```

### `async` and `await`
This is how we write async code that looks like normal, synchronous code.
```dart
void main() async {
  print('Fetching...');
  var news = await fetchNews();
  print(news);
}
```

### Streams
A `Stream` is like a pipe that keeps giving you values over time (e.g., user clicks, sensor data, or chunks of a file).
```dart
Stream<int> countStream(int max) async* {
  for (int i = 1; i <= max; i++) {
    yield i;
  }
}
```

### Why does this exist?
In the old days, you had "Callback Hell," where you’d have five levels of nested functions just to do one thing. `async/await` makes code readable.

### Why is it done this way?
The Event Loop model (similar to Node.js) is very efficient for I/O-bound tasks. Instead of creating a new thread for every request (which is expensive), Dart just parks the current task and moves to the next one in the queue.

### Where it is better
Dart’s Streams are much more powerful and built-in than JavaScript’s equivalents. If you need to handle continuous data, Dart is a joy to work with.

### Where it is worse
Because Dart is single-threaded, if you do a massive computation (like calculating Pi to a billion digits) in an `async` function, it will **still freeze the UI**. `async` does not mean "parallel." For that, you need Isolates.
