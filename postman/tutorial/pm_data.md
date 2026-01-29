# Working with Iteration Data

When you run a collection using the **Collection Runner** or **Newman**, you can provide a data file (CSV or JSON). The `pm.data` object (or `pm.iterationData`) allows you to access the values from that file.

## `pm.iterationData` vs `pm.variables`

While `pm.variables.get()` will find data from your file (because Data scope is part of the lookup chain), using `pm.iterationData` is more explicit and ensures you are getting data from the file, not an environment variable with the same name.

## Examples

### 1. Accessing data in a script
Suppose your CSV file has a column named `username`.

```javascript
// Explicitly get from data file
const user = pm.iterationData.get("username");

// Use it to set a dynamic header in Pre-request Script
pm.request.headers.add({ key: "X-Testing-User", value: user });
```

### 2. Converting to JSON
If you need all data from the current row as an object:
```javascript
const currentRow = pm.iterationData.toJSON();
console.log("Processing row data:", currentRow);
```

## Real-World Scenario: Bulk Testing
If you have a JSON file with 100 test cases:
```json
[
  {"id": 1, "expectedStatus": 200},
  {"id": 999, "expectedStatus": 404}
]
```

You can write a generic test script:
```javascript
const expected = pm.iterationData.get("expectedStatus");

pm.test(`Status should be ${expected}`, function() {
    pm.response.to.have.status(expected);
});
```

---
[← Previous](pm_environment.md) | [Next →](pm_assertions.md)
