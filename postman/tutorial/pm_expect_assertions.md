# Chai-style `pm.expect` Assertions

For more complex data validation, Postman includes the **Chai.js** assertion library. You access this through `pm.expect()`.

## Why use `pm.expect`?
While built-in helpers like `pm.response.to.have.status(200)` are great for basics, `pm.expect` allows you to test specific data inside your JSON objects.

## Core Syntax

```javascript
const jsonData = pm.response.json();

pm.test("User details are correct", function() {
    // Assert existence
    pm.expect(jsonData.user).to.exist;
    
    // Check specific values
    pm.expect(jsonData.user.name).to.eql("John Doe");
    
    // Check types
    pm.expect(jsonData.user.id).to.be.a("number");
    
    // Check array length
    pm.expect(jsonData.roles).to.be.an("array").with.lengthOf(2);
});
```

## Common Matchers

| Matcher | Description |
| :--- | :--- |
| `.to.equal(val)` | Strict equality (`===`) |
| `.to.eql(val)` | Deep equality (works for objects/arrays) |
| `.to.include(val)` | Checks if array or string contains value |
| `.to.be.empty` | Checks if string/array length is 0 |
| `.to.be.true` / `.false` | Boolean checks |
| `.to.be.oneOf([a, b])` | Checks if value is in a list |

## Example: Validating a Nested Object

```javascript
pm.test("Address has correct zip code", function() {
    const zip = pm.response.json().address.zip;
    pm.expect(zip).to.match(/^\d{5}$/); // Using Regex
});
```

---
[← Previous](pm_assertions.md) | [Next →](pm_sendRequest.md)
