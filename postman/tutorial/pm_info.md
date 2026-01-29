# The `pm.info` Object

The `pm.info` object provides metadata about the current request execution. This is particularly useful for debugging or when running collections with multiple iterations.

## Key Properties

| Property | Description |
| :--- | :--- |
| `pm.info.requestName` | The name of the request as defined in Postman. |
| `pm.info.requestId` | A unique ID for the current request. |
| `pm.info.iteration` | The current iteration count (starts at 0). |
| `pm.info.iterationCount` | Total number of iterations scheduled. |
| `pm.info.eventName` | Returns "prerequest" or "test" depending on where the script is running. |

## Examples

### Logging Request Context
```javascript
console.log("Running request: " + pm.info.requestName);
console.log("This is iteration number: " + (pm.info.iteration + 1));
```

### Conditional Logic based on Event
```javascript
if (pm.info.eventName === "prerequest") {
    // Logic that only happens before the request
    pm.variables.set("timestamp", Date.now());
}
```

## Pro Tip
Use `pm.info.iteration` when you are using a data file (CSV/JSON) to track which row of data is currently being processed in your logs.

---
[← Previous](pm_request_response.md) | [Next →](pm_collection_variables.md)
