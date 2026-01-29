# Postman PM Library - Scenario-Based Questions

These questions are common in final technical rounds at **Swiggy, Paytm, Zomato, and Senior SDET roles** at MNCs.

---

**Scenario 1: The 'Token Trap'**
**Question:** Your Login API works, and you save the token to an environment variable. However, the next API in the collection returns "Unauthorized (401)". How do you debug this using the `pm` object?

**Answer:** 
1. **Log the token:** In the Tests tab of the Login API, use `console.log(pm.environment.get("token"))` to ensure it's actually saved.
2. **Inspect the Header:** In the Pre-request script of the failing API, log the request headers: `console.log(pm.request.headers.get("Authorization"))`.
3. **Common Cause:** Often, the environment variable isn't wrapped in `{{ }}` in the Postman UI, or there's a typo in the header name (e.g., "Autherization").

---

**Scenario 2: Data-Driven Testing (CSV)**
**Question:** You are testing an Indian Banking API where you need to verify 500 different account numbers from a CSV file. How do you ensure the test fails if a specific account number from the file isn't found in the API response?

**Answer:** 
Use `pm.iterationData`.

```javascript
const expectedAccount = pm.iterationData.get("account_number");
const responseData = pm.response.json();

pm.test(`Checking Account: ${expectedAccount}`, function () {
    const foundAccount = responseData.accounts.find(a => a.id === expectedAccount);
    pm.expect(foundAccount, `Account ${expectedAccount} not found in response`).to.exist;
});
```

---

**Scenario 3: API Chaining (Swiggy Order Flow)**
**Question:** You need to automate: 1. Search Restaurant -> 2. Select Item -> 3. Place Order. The `placeOrder` API requires an `itemId` and `restaurantId` from the first two responses. How do you implement this?

**Answer:** 
- **Request 1 (Search):** `pm.environment.set("resId", res.json().restaurants[0].id);`
- **Request 2 (Item):** `pm.environment.set("itemId", res.json().items[0].id);`
- **Request 3 (Order):** Use `{{resId}}` and `{{itemId}}` in the body.
- **Cleanup:** In Request 3 Tests, use `pm.environment.unset("resId")` and `pm.environment.unset("itemId")` to keep the environment clean.

---

**Scenario 4: Handling 'Retry' Logic**
**Question:** An API is flaky and sometimes returns a 503 error. How can you write a script to retry the request once if it fails?

**Answer:** 
Note: Postman doesn't have a native "retry" button for single requests, but you can control the workflow.

```javascript
if (pm.response.code === 503 && !pm.variables.get("retried")) {
    pm.variables.set("retried", true);
    postman.setNextRequest(pm.info.requestName); // Re-run this request
} else {
    pm.variables.unset("retried");
}
```

---

**Scenario 5: Comparing Two APIs**
**Question:** You have a Legacy API and a New API. You need to ensure both return the exact same user list. How do you do this?

**Answer:** 
1. Run the Legacy API and save the response to a global variable: `pm.globals.set("legacy_data", JSON.stringify(pm.response.json()));`.
2. Run the New API. In its Tests:
```javascript
const oldData = JSON.parse(pm.globals.get("legacy_data"));
const newData = pm.response.json();
pm.test("Regression Check: Data matches legacy", () => {
    pm.expect(newData).to.eql(oldData);
});
```

---

**Scenario 6: Validating Empty States**
**Question:** How do you test that a search for a non-existent item (e.g., "iPhone 25") returns a 200 OK but with an empty list and a "no results" message?

**Answer:** 
```javascript
pm.test("Empty Search Result Validation", () => {
    const data = pm.response.json();
    pm.response.to.have.status(200);
    pm.expect(data.items).to.be.an("array").that.is.empty;
    pm.expect(data.message).to.equal("No results found");
});
```

---

**Scenario 7: Conditional Workflow Execution**
**Question:** In a collection of 10 requests, if the 3rd request (Payment) fails, you want to skip the remaining 7 requests and stop. How?

**Answer:** 
```javascript
if (pm.response.code !== 200) {
    postman.setNextRequest(null); // This stops the collection runner
}
```

---

**Scenario 8: Performance Benchmark Scenario**
**Question:** Your manager wants a report of all APIs that take longer than 1 second to respond in the QA environment. How do you automate this?

**Answer:** 
Add a test in the **Collection Level** Tests tab:
```javascript
pm.test("SLA Check: Response time < 1000ms", function () {
    pm.expect(pm.response.responseTime).to.be.below(1000);
});
```
Because it's at the collection level, it runs for *every* request. Any failure will be captured in the Newman report.

---

**Scenario 9: Security/Masking**
**Question:** Your company has strict PII (Personally Identifiable Information) rules. How do you ensure your `console.log` doesn't leak customer phone numbers in the Postman Console?

**Answer:** 
```javascript
let phone = pm.response.json().phone;
let maskedPhone = phone.replace(/.(?=.{4})/g, "*"); // Mask all but last 4 digits
console.log("Logged Phone:", maskedPhone);
```

---

**Scenario 10: Newman Integration Issue**
**Question:** A script works perfectly in the Postman App but fails when running via Newman in Jenkins. What could be the cause?

**Answer:** 
1. **Environment File:** You forgot to export the latest environment file or pass it to Newman with `-e`.
2. **Global Variables:** Newman doesn't persist global variables across runs unless you export them back.
3. **Wait times:** The CI server might be slower, causing response time assertions to fail.
4. **Network/Proxy:** The Jenkins agent might not have the same proxy settings/access as your local machine.
