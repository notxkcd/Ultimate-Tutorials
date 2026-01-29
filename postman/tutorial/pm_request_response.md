# Request and Response Data

The `pm` library allows you to inspect everything about the HTTP exchange.

## `pm.request`: Inspecting the Outgoing Call

Available in both Pre-request and Test scripts.

```javascript
// Log the request method (GET, POST, etc.)
console.log("Method:", pm.request.method);

// Check a specific header
let contentType = pm.request.headers.get("Content-Type");
console.log("Sending as:", contentType);

// Inspect the request body (if it's JSON)
if (pm.request.body.mode === 'raw') {
    let bodyData = JSON.parse(pm.request.body.raw);
    console.log("Request Payload:", bodyData);
}
```

## `pm.response`: Inspecting the Result

Only available in **Test scripts**.

### 1. Status Information
```javascript
console.log("Status Code:", pm.response.code); // 200
console.log("Status String:", pm.response.status); // "OK"
console.log("Response Time:", pm.response.responseTime); // in ms
```

### 2. Response Body
Postman makes it easy to parse different body types.

```javascript
// Parse JSON response
const jsonData = pm.response.json();
console.log("User Email:", jsonData.user.email);

// Get raw text response
const textData = pm.response.text();

// Check if it's a specific format
pm.test("Response is JSON", function() {
    pm.response.to.be.json;
});
```

### 3. Headers and Cookies
```javascript
// Check a response header
let server = pm.response.headers.get("Server");

// Check for a cookie
let hasSession = pm.response.cookies.has("session_id");
```

## Practical Use Case: Validating Content Type

```javascript
pm.test("Content-Type is application/json", function () {
    pm.response.to.have.header("Content-Type", "application/json; charset=utf-8");
});
```

---
[← Previous](pm_variables.md) | [Next →](pm_info.md)
