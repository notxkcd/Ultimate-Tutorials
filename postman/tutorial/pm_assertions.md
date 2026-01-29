# Basic Assertions with `pm.test`

Testing is the core of API automation. Postman provides the `pm.test()` function to group your assertions and report results.

## The `pm.test()` Structure

Every test follows this pattern:
```javascript
pm.test("Clear description of what you are testing", function () {
    // Assertion logic goes here
});
```

## Common Built-in Assertions

Postman's `pm.response` object has built-in helpers for common checks:

### 1. Status Codes
```javascript
pm.test("Status is 200 OK", function () {
    pm.response.to.have.status(200);
});

pm.test("Status is a Success (2xx)", function () {
    pm.response.to.be.success;
});
```

### 2. Response Time
```javascript
pm.test("Response time is less than 500ms", function () {
    pm.expect(pm.response.responseTime).to.be.below(500);
});
```

### 3. Body Content
```javascript
pm.test("Body contains 'Active'", function () {
    pm.response.to.have.body("Active");
});

pm.test("Body matches string", function () {
    pm.response.to.have.status("Created");
});
```

## What happens if a test fails?
If an assertion inside `pm.test` fails, the test is marked as "Failed" in the Postman UI, and subsequent code *inside that specific test function* will not run. However, other `pm.test` blocks in the same script *will* still execute.

---
[← Previous](pm_data.md) | [Next →](pm_expect_assertions.md)
