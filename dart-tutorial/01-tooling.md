# PHASE 1 — Tooling Without Ceremony

Most modern languages come with a massive pile of "tooling" that you are told to just accept. Dart is no different. It’s heavy, it’s Google-branded, but at least it works consistently.

### Installing Dart
If you have Flutter, you already have Dart. It’s in the `bin` folder of your Flutter SDK. If you don't want Flutter, you can install the Dart SDK standalone. 

Check if it's working:
```bash
dart --version
```
If that doesn't work, fix your PATH. I'm not going to hold your hand through setting environment variables.

### The `dart` command
The `dart` executable is your god now. It does everything:
- `dart run`: Runs your code.
- `dart compile`: Turns your code into a binary.
- `dart pub`: Manages your dependencies.
- `dart format`: Fixes your messy indentation.
- `dart analyze`: Tells you where you messed up.

### Running your first script
Create a file called `hello.dart`:
```dart
void main() {
  print('Hello, minimalist.');
}
```
Run it:
```bash
dart run hello.dart
```
No compiling step, no complex setup. For small scripts, Dart acts like an interpreted language.

### Project Structure
When you move beyond a single file, you use `dart create`. 
```bash
dart create my_app
```
This generates a folder with:
- `bin/`: Where your entry point (the `main` function) lives.
- `lib/`: Where your actual logic should go.
- `pubspec.yaml`: The manifest file for dependencies.
- `.dart_tool/`: A hidden folder full of junk that Dart needs to work. Ignore it.

### Why does this exist?
The `dart` command exists to consolidate everything. In the old days, you had `pub`, `dartanalyzer`, `dartdoc`, and `dartfmt` as separate commands. Google finally realized that was stupid and put them all under one roof.

### Why is it done this way?
It’s done this way to ensure everyone’s Dart project looks the same. It’s opinionated. If you put your code in a folder called `src` instead of `lib`, the tooling will complain. It’s rigid, but it prevents bikeshedding.

### Why this is annoying
The Dart SDK is huge. For a language that claims to be "client-optimized," the compiler and VM take up a lot of space. Also, the `.dart_tool` folder will grow to hundreds of megabytes for no apparent reason. It’s a bit of a "black box" that produces a lot of cache files.

### Why should you care?
Because once you learn the `dart` command, you know the whole lifecycle. There are no hidden build systems like Gradle or Maven to fight with (until you get to Flutter, but we aren't there yet). It’s predictable.
