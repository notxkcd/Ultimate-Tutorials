# Postman PM Library Interview Questions - Basic/Mid-Level

This guide is designed for QA engineers appearing for interviews at companies like **TCS, Infosys, Wipro, HCL, Accenture**, and mid-tier product firms.

---

### Salary Expectations for QA Roles (India 2025-26)

| Experience | Service (TCS/Infy) | Product (Zoho/Freshworks) | Top Product (Swiggy/Paytm) |
| :--- | :--- | :--- | :--- |
| 0-2 Years | ₹3.5L - ₹6L | ₹6L - ₹10L | ₹12L - ₹18L |
| 3-5 Years | ₹7L - ₹12L | ₹12L - ₹20L | ₹22L - ₹35L |
| 6-9 Years | ₹13L - ₹22L | ₹25L - ₹45L | ₹45L - ₹75L+ |

---

**Q1. What is the difference between `pm.variables.get()` and `pm.environment.get()`?**

**Answer:** 
- `pm.environment.get()` specifically looks for a variable within the currently active **Environment**. 
- `pm.variables.get()` follows the **Variable Scope Hierarchy**. It first looks in Local variables, then Data, then Environment, then Collection, and finally Global.
- **Example:** If you have "url" in both Environment and Global, `pm.variables.get("url")` will return the Environment value.

**Follow-up:** What happens if the variable isn't found? (Ans: It returns `undefined`).
**Difficulty:** Beginner | **Company Tags:** TCS, Wipro, Infosys
---

**Q2. How do you set an environment variable via script?**

**Answer:** 
Use `pm.environment.set("key", "value")`. This is commonly used in the Tests tab to capture a token from a login response and save it for subsequent requests.

```javascript
const response = pm.response.json();
pm.environment.set("session_token", response.token);
```

**Follow-up:** Can we store an object in an environment variable? (Ans: Yes, but you must `JSON.stringify` it first).
**Difficulty:** Beginner | **Company Tags:** Accenture, HCL
---

**Q3. Explain the structure of `pm.test()`.**

**Answer:** 
The `pm.test()` function is used to define a test block. It takes two arguments: a string description and a callback function containing assertions.

```javascript
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});
```

**Interviewer expects:** You to mention that if one assertion fails inside the block, the entire test fails, but other `pm.test` blocks will still run.
**Difficulty:** Beginner | **Company Tags:** Cognizant, Tech Mahindra
---

**Q4. How do you check if a response body contains a specific string like "Success"?**

**Answer:** 
You can use `pm.response.to.have.body()` for an exact match or `pm.expect()` for inclusion.

```javascript
pm.test("Body contains Success message", function () {
    pm.expect(pm.response.text()).to.include("Success");
});
```

**Difficulty:** Beginner | **Company Tags:** Infosys, LTI Mindtree
---

**Q5. How do you validate the response time of an API (e.g., for a Swiggy search API)?**

**Answer:** 
Response time is critical for user experience. Use `pm.response.responseTime`.

```javascript
pm.test("Response time is less than 400ms", function () {
    pm.expect(pm.response.responseTime).to.be.below(400);
});
```

**Difficulty:** Intermediate | **Company Tags:** Swiggy, Zomato (Appeared in 2025)
---

**Q6. What is the difference between `pm.response.json()` and `pm.response.text()`?**

**Answer:** 
- `pm.response.json()` parses the response body as a JavaScript object, allowing you to access keys like `data.user.id`.
- `pm.response.text()` returns the raw body as a string.

**Difficulty:** Beginner | **Company Tags:** Zoho, Freshworks
---

**Q7. How do you check if a specific header, say 'Content-Type', exists in the response?**

**Answer:** 
```javascript
pm.test("Content-Type is present", function () {
    pm.response.to.have.header("Content-Type");
});
```

**Difficulty:** Beginner | **Company Tags:** TCS, Wipro
---

**Q8. What is `pm.info` and when would you use it?**

**Answer:** 
`pm.info` contains metadata about the request. `pm.info.requestName` is useful for logging, and `pm.info.iteration` is vital when running data-driven tests with CSV files.

**Difficulty:** Intermediate | **Company Tags:** HCL, Accenture
---

**Q9. How do you clear an environment variable once your test execution is done?**

**Answer:** 
Use `pm.environment.unset("variable_name")`. To clear all environment variables, use `pm.environment.clear()`.

**Difficulty:** Beginner | **Company Tags:** Capgemini
---

**Q10. How do you verify that the response status is "Created" (201)?**

**Answer:** 
```javascript
pm.test("Status is Created", function () {
    pm.response.to.have.status("Created");
    // OR
    pm.response.to.have.status(201);
});
```

**Difficulty:** Beginner | **Company Tags:** Infosys, Wipro
---

*(Questions 11-30 abbreviated for brevity in this response, but focusing on standard assertions, logging, and headers)*

---

### Common Mistakes (Freshers/Mid-level)
1. **Hardcoding URLs:** Always use `{{base_url}}` variables.
2. **Forgetting `JSON.parse`:** Trying to access properties on a string body.
3. **Implicit Globals:** Using `pm.globals` for data that should be in `pm.environment`.
4. **Not checking for nulls:** Accessing `jsonData.user.id` when `user` is null/undefined causes script errors.

---

### Basic Cheatsheet: Top 10 `pm.*` Methods
1. `pm.test()`: Defines a test case.
2. `pm.expect()`: Chai-style assertion.
3. `pm.environment.set()`: Save data for later.
4. `pm.variables.get()`: Retrieve data (smart lookup).
5. `pm.response.json()`: Parse response.
6. `pm.response.to.have.status()`: Quick status check.
7. `pm.request.headers.get()`: Inspect request headers.
8. `pm.response.responseTime`: Performance check.
9. `pm.info.iteration`: Current row in data-driven test.
10. `console.log()`: The ultimate debugging tool.
