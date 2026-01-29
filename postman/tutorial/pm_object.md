# The `pm` Object

The `pm` object is the entry point for all scripting in Postman. It is automatically available in both Pre-request and Test scripts.

## Anatomy of the `pm` Object

Think of the `pm` object as a toolbox. Inside this toolbox, you have several specialized drawers:

| Component | Description |
| :--- | :--- |
| `pm.variables` | Access variables across all scopes. |
| `pm.environment` | Specifically for environment-scoped variables. |
| `pm.globals` | Specifically for global-scoped variables. |
| `pm.request` | Details about the request being sent. |
| `pm.response` | Details about the response received (only in Tests). |
| `pm.test()` | The function used to wrap your test logic. |
| `pm.expect()` | The assertion library (based on Chai.js). |
| `pm.sendRequest()` | Make asynchronous HTTP calls from within a script. |

## Basic Usage Example

In a **Test script**, you might check the response status like this:

```javascript
// Using the pm object to verify the status code
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});
```

In a **Pre-request script**, you might log the request URL:

```javascript
// Accessing request details via pm
console.log("Sending request to: " + pm.request.url.toString());
```

## Pro Tip
The `pm` object is constantly evolving. While older versions of Postman used objects like `postman` or `tests`, the `pm.*` API is the modern, recommended standard.

---
[← Previous](introduction.md) | [Next →](pm_variables.md)
