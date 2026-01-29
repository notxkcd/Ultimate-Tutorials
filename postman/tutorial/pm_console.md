# Logging and Debugging

Debugging scripts in Postman can be tricky without visibility. The **Postman Console** is your best friend.

## Opening the Console
Press `Ctrl + Alt + C` (Windows/Linux) or `Cmd + Option + C` (Mac) to see the console output.

## Logging Methods

| Method | Use Case |
| :--- | :--- |
| `console.log()` | General information and variable values. |
| `console.info()` | Highlights information (often blue in console). |
| `console.warn()` | Warnings (yellow). |
| `console.error()` | Errors (red). Useful for catch blocks. |
| `console.clear()` | Clears the console window. |

## Examples

### Logging Variables
```javascript
const data = pm.response.json();
console.log("Raw Response Data:", data);
console.log("User ID is:", data.id);
```

### Visualizing Objects
```javascript
const user = { name: "Alice", role: "Admin" };
console.log("Current User Object: %j", user); // %j formats as JSON
```

### Conditional Logging
```javascript
if (pm.response.code !== 200) {
    console.error("Request Failed! Status:", pm.response.status);
    console.warn("Response body was:", pm.response.text());
}
```

---
[← Previous](pm_cookie_headers.md) | [Next →](pm_encryption.md)
