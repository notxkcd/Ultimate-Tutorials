# Practical End-to-End Examples

Let's combine everything we've learned into realistic scenarios.

## Scenario 1: Authentication Chaining
**Goal:** Get a login token, save it to the environment, and use it to verify user details.

**Request 1 (POST /login) - Tests:**
```javascript
pm.test("Login successful", () => {
    pm.response.to.have.status(200);
    const body = pm.response.json();
    
    pm.expect(body.token).to.exist;
    // Save token for next requests
    pm.environment.set("auth_token", body.token);
});
```

**Request 2 (GET /user/profile) - Pre-request Script:**
```javascript
const token = pm.environment.get("auth_token");
pm.request.headers.add({ key: 'Authorization', value: `Bearer ${token}` });
```

---

## Scenario 2: Validating a List of Resources
**Goal:** Check that every item in a list has a valid price and status.

**Tests:**
```javascript
pm.test("All products are valid", () => {
    const products = pm.response.json().items;
    
    pm.expect(products).to.be.an("array");
    
    products.forEach((product) => {
        pm.expect(product.price).to.be.a("number").and.at.least(0);
        pm.expect(product.status).to.be.oneOf(["active", "out_of_stock"]);
    });
});
```

---

## Scenario 3: Conditional Workflow
**Goal:** If a request fails, stop the collection run.

**Tests:**
```javascript
if (pm.response.code !== 200) {
    console.error("Critical failure. Stopping execution.");
    postman.setNextRequest(null); // This stops the runner
} else {
    console.log("Success. Moving to next request.");
}
```

---
[← Previous](pm_custom_functions.md) | [Next →](resources.md)
