# PHASE 17 — Dart in the Real World

Most people assume Dart = Flutter. That’s a mistake. Dart is a capable language on its own, but it has a specific place in the ecosystem.

### Server-side Dart
There are frameworks like `Shelf` or `Dart Frog` for building APIs. They are fast, type-safe, and easy to deploy. However, the ecosystem is small compared to Go or Node.js. If you need a library for some obscure payment gateway, you’ll probably have to write it yourself.

### CLI Tools
This is where Dart shines outside of Flutter. You can write a tool, run `dart compile exe`, and give that binary to a friend. They don't need Dart installed to run it.

### Why Dart is niche
It’s niche because Google didn't try to make it a general-purpose language for everything until recently. It was always "the web language" or "the Flutter language." 

### Why niche isn’t bad
Niche means the people who use it are usually there for a reason, not just because it's the industry standard. The libraries that *do* exist are often high quality and well-maintained.

### Maintenance Concerns
The biggest risk with Dart is Google. If they pull the plug on Flutter, Dart’s future is uncertain. This is "Vendor Lock-in." You are betting on Google’s continued interest in mobile development.

### Long-term viability
Despite the risks, Dart is used internally at Google for some of their biggest money-makers (like Google Ads). It’s not going away tomorrow, but it’s something to keep in the back of your mind.
