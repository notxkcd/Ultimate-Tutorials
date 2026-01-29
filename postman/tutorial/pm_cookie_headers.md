# Cookies and Headers

The `pm` object gives you granular control over the "envelope" of your HTTP requests.

## Managing Headers

### Accessing Request Headers
```javascript
// In Pre-request Script
let auth = pm.request.headers.get("Authorization");
if (!auth) {
    pm.request.headers.add({ key: "Authorization", value: "Bearer " + pm.variables.get("token") });
}
```

### Checking Response Headers
```javascript
pm.test("Server is using Nginx", function () {
    pm.response.to.have.header("Server", "nginx");
});
```

## Managing Cookies

Postman has a **Cookie Jar** that usually handles cookies automatically, but you can also interact with them via script.

### Accessing Response Cookies
```javascript
// Check if a specific cookie exists
pm.test("Session cookie is present", function() {
    pm.expect(pm.response.cookies.has("session_id")).to.be.true;
});

// Get cookie value
let myCookie = pm.response.cookies.get("session_id");
console.log("Cookie value:", myCookie);
```

### Pro Tip: The `pm.cookies` Jar
To programmatically set cookies for a specific domain (security permitting):
```javascript
const jar = pm.cookies.jar();
jar.set("example.com", "my_cookie", "value", (err, cookie) => {
   if (err) console.error(err);
});
```

---
[← Previous](pm_sendRequest.md) | [Next →](pm_console.md)
