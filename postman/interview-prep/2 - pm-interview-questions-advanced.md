# Postman PM Library Interview Questions - Advanced (SDET Level)

Focus: **Zoho, Freshworks, Paytm, Razorpay, Swiggy**, and Senior roles in **Service MNCs**.

---

**Q31. How do you implement OAuth2 token refresh automation in Postman?**

**Answer:** 
You can use `pm.sendRequest` in the **Pre-request Script** of a collection or folder. Check if the token is expired (or missing), then call the Auth API, save the new token to an environment variable, and then the actual request proceeds with the updated token.

```javascript
const tokenExpiry = pm.environment.get("token_expiry");
if (!tokenExpiry || Date.now() > tokenExpiry) {
    pm.sendRequest({
        url: 'https://auth.razorpay.com/token',
        method: 'POST',
        body: { mode: 'formdata', formdata: [{key: 'grant_type', value: 'refresh_token'}] }
    }, (err, res) => {
        pm.environment.set("access_token", res.json().access_token);
        pm.environment.set("token_expiry", Date.now() + 3600000);
    });
}
```

**Difficulty:** Advanced | **Company Tags:** Paytm, Razorpay (Fintech context)
---

**Q32. How do you perform JSON Schema validation in Postman?**

**Answer:** 
Postman supports `ajv` (Another JSON Validator) library.

```javascript
const schema = {
    "type": "object",
    "properties": {
        "id": { "type": "number" },
        "name": { "type": "string" }
    },
    "required": ["id", "name"]
};

pm.test("Schema is valid", function () {
    pm.response.to.have.jsonSchema(schema);
});
```

**Interviewer expects:** Mentioning that this ensures contract testing between frontend and backend.
**Difficulty:** Advanced | **Company Tags:** Freshworks, Zoho
---

**Q33. What is `pm.sendRequest` and how is it different from a standard Postman request?**

**Answer:** 
`pm.sendRequest` allows you to trigger an asynchronous HTTP request *from within a script*. This is used for setup/teardown (e.g., deleting a user created during a test) or for chaining requests where the second request isn't part of the main collection flow.

**Follow-up:** Does it support async/await? (Ans: No, it uses callbacks).
**Difficulty:** Advanced | **Company Tags:** Swiggy, Accenture
---

**Q34. How do you handle dynamic signatures (HMAC-SHA256) for secure APIs like Razorpay?**

**Answer:** 
Use the built-in `CryptoJS` library.

```javascript
const secret = "your_secret";
const body = pm.request.body.raw;
const signature = CryptoJS.HmacSHA256(body, secret).toString();
pm.request.headers.add({ key: 'X-Razorpay-Signature', value: signature });
```

**Difficulty:** Advanced | **Company Tags:** Razorpay, PhonePe
---

**Q35. Explain how to run Postman collections in a Jenkins CI/CD pipeline.**

**Answer:** 
1. Use **Newman**, the CLI runner for Postman.
2. Install Newman in the Jenkins agent (`npm install -g newman`).
3. Command: `newman run my_collection.json -e my_env.json -r cli,junit`.
4. The `junit` reporter generates an XML file that Jenkins can use to display test results.

**Difficulty:** Advanced | **Company Tags:** All companies with CI/CD focus
---

**Q36. How do you handle a scenario where an API returns an array, and you need to assert that every item has a specific property?**

**Answer:** 
```javascript
pm.test("All items have 'price' field", function () {
    const items = pm.response.json().data;
    items.forEach((item, index) => {
        pm.expect(item.price, `Item at index ${index} missing price`).to.exist;
    });
});
```

**Difficulty:** Intermediate | **Company Tags:** Zomato, Swiggy
---

**Q37. What is `pm.variables.replaceIn()`?**

**Answer:** 
This method allows you to evaluate dynamic variables within a string.
`let url = pm.variables.replaceIn("https://{{host}}/api/{{version}}");`
It replaces the placeholders with actual values from the variable scopes.

**Difficulty:** Advanced | **Company Tags:** Zoho
---

*(Questions 38-50 focus on error handling, multi-part data, and workflow control with setNextRequest)*

---

### Advanced Cheatsheet: Top 10 SDET methods
1. `pm.sendRequest()`: Asynchronous calls.
2. `CryptoJS.*`: For security/hashing.
3. `pm.response.to.have.jsonSchema()`: Contract testing.
4. `postman.setNextRequest()`: Workflow control.
5. `pm.cookies.jar()`: Programmatic cookie management.
6. `pm.variables.replaceIn()`: Template string resolution.
7. `pm.iterationData.get()`: Accessing CSV/JSON row data.
8. `pm.response.to.be.success`: 2xx check.
9. `pm.response.to.be.error`: 4xx/5xx check.
10. `JSON.stringify()`: Serializing objects for storage.

---

### Interviewer Tips for Advanced Rounds:
- **Don't just say 'it works':** Explain *why* you chose a specific scope (e.g., "I used collection variables here so the data persists across the run but doesn't pollute the environment").
- **Mention Performance:** When talking about `pm.response.responseTime`, explain that you use it to catch regressions in sprint-over-sprint performance.
