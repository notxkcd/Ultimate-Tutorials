# Complete Postman PM Library Tutorial

Here are all the Markdown files for the complete Postman PM library tutorial. Each file is ready to save and use.

## index.md

```markdown
# Postman PM Library Tutorial

Welcome to the complete guide to Postman's **PM library** (Postman Sandbox)! This tutorial teaches you everything you need to know about writing powerful test scripts in Postman.

## What You'll Learn
- All PM library objects and methods
- Real-world testing examples
- Variable management, assertions, and request chaining
- Debugging and best practices

## Prerequisites
- Basic Postman knowledge (collections, requests)
- Familiarity with JavaScript basics
- Postman account (free version works)

## Tutorial Structure
- [Introduction →](introduction.md)
- [PM Object Overview →](pm_object.md)
- [Variables →](pm_variables.md)
- [Request/Response →](pm_request_response.md)
- [Info & Metadata →](pm_info.md)
- [Collection Variables →](pm_collection_variables.md)
- [Environment Variables →](pm_environment.md)
- [Test Data →](pm_data.md)
- [Assertions →](pm_assertions.md)
- [Expect Assertions →](pm_expect_assertions.md)
- [Send Requests →](pm_sendRequest.md)
- [Cookies/Headers →](pm_cookie_headers.md)
- [Console Logging →](pm_console.md)
- [Encryption →](pm_encryption.md)
- [Custom Functions →](pm_custom_functions.md)
- [Practical Examples →](pm_practical_examples.md)

**Ready? Let's dive into the PM library! → [Start Here](introduction.md)**
```


## introduction.md

```markdown
# Introduction to PM Library

The **PM library** is Postman's secret weapon for writing powerful test automation scripts. Think of it as your JavaScript toolkit that runs inside Postman's sandbox.

## What is PM Library?
- **PM** = Postman object containing all testing superpowers
- Runs in **Pre-request Scripts** and **Tests** tabs
- Synchronous by default (with async options)
- Access to requests, responses, variables, and more

## Where It Runs
```

Collection Pre-request Script (runs once per collection)
├── Request Pre-request Script (runs before each request)
│   └── Tests Script (runs after each request)
└── Collection Tests Script (runs once after collection)

```

## Why Use PM Library?
```

✅ Validate API responses automatically
✅ Chain requests (request → response → next request)
✅ Manage variables across tests
✅ Create data-driven tests
✅ Mock external services

```

**Pro Tip:** Always write tests in the **Tests** tab for response validation.

[← Back to Index](index.md) | [Next → PM Object](pm_object.md)
```


## pm_object.md

```markdown
# The PM Object

The `pm` object is your main gateway to Postman's testing universe. It's available everywhere scripts run.

## PM Object Structure
```

pm
├── variables     // All variables (local, environment, global)
├── environment   // Current environment
├── globals       // Global variables
├── request       // Current request data
├── response      // Current response data
├── info          // Request metadata
├── test          // Test assertions
├── expect        // Chai-style assertions
├── sendRequest   // Make HTTP requests from tests
└── console       // Logging/debugging

```

## Quick Example
```javascript
// Tests tab - simple pm usage
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.environment.set("userId", pm.response.json().id);
console.log("Request name:", pm.info.requestName);
```

**Every script starts with `pm` - it's always available!**

[← Previous](introduction.md) | [Next → Variables](pm_variables.md)

```

## pm_variables.md
```markdown
# Working with Variables

Variables store data across requests. PM gives you multiple scopes: local, environment, collection, global.

## Variable Hierarchy (Highest Priority First)
1. **Local** (`pm.variables`) - request-specific
2. **Collection** - collection-specific  
3. **Environment** - environment-specific
4. **Global** - account-wide

## Key Methods
```javascript
// Set variable
pm.variables.set("myVar", "value");
pm.environment.set("envVar", 123);
pm.globals.set("globalVar", true);

// Get variable  
pm.variables.get("myVar");
pm.environment.get("envVar") || "default";

// Clear variable
pm.environment.unset("envVar");
pm.environment.clear(); // Clear all environment vars
```


## Real Example - User Registration

```javascript
// Tests tab - after registration request
const response = pm.response.json();
pm.environment.set("userId", response.id);
pm.environment.set("authToken", response.token);
pm.collectionVariables.set("baseUserId", response.id);

// Next request can use these automatically
// {{userId}} and {{authToken}} in URL/body
```

**Pro Tip:** Use `||` for defaults: `pm.environment.get("token") || "default"`

[← Previous](pm_object.md) | [Next → Request/Response](pm_request_response.md)

```

## pm_request_response.md
```markdown
# Request & Response Objects

Access everything about the current request and response through `pm.request` and `pm.response`.

## Response Object
```javascript
pm.response
  .to.have.status(200)           // Status code
  .code                          // 200
  .status                        // "OK"
  .headers                       // Header object
  .json()                        // Parsed JSON
  .text()                        // Raw text
  .responseTime                  // ms
```


## Request Object

```javascript
pm.request
  .url                           // Full URL
  .method                        // "GET", "POST"
  .headers                       // Request headers
  .body.toString()               // Request body
```


## Complete Example

```javascript
pm.test("User API works", function () {
    // Check response
    pm.response.to.have.status(200);
    
    const jsonData = pm.response.json();
    pm.expect(jsonData.id).to.be.a('number');
    pm.expect(jsonData.email).to.match(/@example\.com$/);
    
    // Log response time
    console.log("Response time:", pm.response.responseTime, "ms");
    
    // Save data for next request
    pm.environment.set("userEmail", jsonData.email);
});
```

**Chain methods like `.json().id` to drill down into nested data!**

[← Previous](pm_variables.md) | [Next → Info Object](pm_info.md)

```

## pm_info.md
```markdown
# PM Info Object

`pm.info` provides metadata about the current execution context.

## Key Properties
```

pm.info
├── requestName      // "Create User"
├── requestId        // Unique ID
├── collectionName   // "User API Tests"
├── collectionId
├── iteration        // Current iteration (0-based)
├── iterations       // Total iterations
└── environment.name // Current environment

```

## Practical Example
```javascript
pm.test("Conditional test based on iteration", function () {
    if (pm.info.iteration === 0) {
        pm.expect(pm.response.responseTime).to.be.below(500);
    }
    
    console.log(`Testing ${pm.info.requestName} (${pm.info.iteration + 1}/${pm.info.iterations})`);
    
    pm.environment.set("iteration", pm.info.iteration);
});
```


## Iteration Logging

```javascript
// Perfect for data-driven tests
console.table({
    request: pm.info.requestName,
    iteration: pm.info.iteration,
    status: pm.response.code,
    time: pm.response.responseTime
});
```

**Use `pm.info.iteration` for data-driven test logic!**

[← Previous](pm_request_response.md) | [Next → Collection Variables](pm_collection_variables.md)

```

## pm_collection_variables.md
```markdown
# Collection Variables

Collection variables persist across all requests in a collection, regardless of environment.

## Managing Collection Variables
```javascript
// Set collection variable
pm.collectionVariables.set("collectionBaseUrl", "https://api.example.com");
pm.collectionVariables.set("adminToken", "abc123");

// Get collection variable
const baseUrl = pm.collectionVariables.get("collectionBaseUrl");

// Clear specific variable
pm.collectionVariables.unset("adminToken");

// Clear all collection variables
pm.collectionVariables.clear();
```


## Real-World Example

```javascript
// First request - set collection defaults
pm.collectionVariables.set("apiVersion", "v1");
pm.collectionVariables.set("testRunId", Date.now());

// All other requests use {{apiVersion}} and {{testRunId}}
// Works across environments!
```


## When to Use Collection Variables

- API base URLs
- Test run identifiers
- Shared configuration
- Defaults that rarely change

**Pro Tip:** Collection vars override environments but are scoped to the collection.**

[← Previous](pm_info.md) | [Next → Environment Variables](pm_environment.md)

```

## pm_environment.md
```markdown
# Environment Variables

Environment variables are perfect for switching between dev/staging/prod or different test accounts.

## Complete Environment Workflow
```javascript
// 1. Set environment variables
pm.environment.set("baseUrl", "https://api-dev.example.com");
pm.environment.set("username", "testuser@example.com");
pm.environment.set("userId", null); // Initialize as null

// 2. Use in requests (automatically)
// GET {{baseUrl}}/users/{{userId}}

// 3. Update after responses
pm.test("Update user ID", function () {
    const user = pm.response.json();
    pm.environment.set("userId", user.id);
    
    // Validate environment variable
    pm.expect(pm.environment.get("userId")).to.equal(user.id);
});
```


## Environment Helpers

```javascript
// Get with default
const token = pm.environment.get("token") || "default-token";

// Check if variable exists
if (pm.environment.has("userId")) {
    console.log("User ID available:", pm.environment.get("userId"));
}

// Names of all environment variables
console.log(pm.environment.toObject());
```

**Environment variables make your tests portable across environments!**

[← Previous](pm_collection_variables.md) | [Next → Test Data](pm_data.md)

```

## pm_data.md
```markdown
# Data-Driven Testing with pm.iterationData

Load CSV/JSON data files to run the same test with different inputs.

## Setup Data File (users.csv)
```csv
name,email,role
John,john@example.com,admin
Jane,jane@example.com,user
Bob,bob@example.com,guest
```


## Accessing Test Data

```javascript
pm.test("Validate user creation with data", function () {
    // Access current row data
    const name = pm.iterationData.get("name");
    const email = pm.iterationData.get("email");
    const role = pm.iterationData.get("role");
    
    console.log(`Testing user: ${name} (${role})`);
    
    // Validate response matches input
    const responseUser = pm.response.json();
    pm.expect(responseUser.name).to.equal(name);
    pm.expect(responseUser.email).to.equal(email);
    pm.expect(responseUser.role).to.equal(role);
});
```


## All Data Access Methods

```javascript
pm.iterationData.get("columnName")      // Single value
pm.iterationData.toObject()             // All row data
pm.info.iteration                      // Current row (0,1,2...)
```

**Pro Tip:** Use meaningful CSV column names matching your JSON response keys!**

[← Previous](pm_environment.md) | [Next → Assertions](pm_assertions.md)

```

## pm_assertions.md
```markdown
# Basic Assertions with pm.test()

`pm.test()` creates test cases that appear in Postman's test results.

## Simple Test Structure
```javascript
pm.test("Test name appears in results", function () {
    // Your assertions here
    pm.response.to.have.status(200);
});
```


## Common Assertions

```javascript
pm.test("Status and content type", function () {
    pm.response.to.have.status(200);
    pm.response.to.have.header("Content-Type", "application/json");
});

pm.test("Response body validation", function () {
    const json = pm.response.json();
    pm.expect(json).to.be.an("object");
    pm.expect(json.id).to.be.a("number");
    pm.expect(json.active).to.be.true;
});
```


## Chaining Tests

```javascript
pm.test("Complete user validation", function () {
    pm.response.to.have.status(200)
             .to.have.jsonBody({})  // Schema validation
             .and.to.have.jsonBodySchema({
                 "type": "object",
                 "properties": {
                     "id": { "type": "integer" },
                     "email": { "type": "string" }
                 }
             });
});
```

**Every `pm.test()` call = one test result in the UI!**

[← Previous](pm_data.md) | [Next → Expect Assertions](pm_expect_assertions.md)

```

## pm_expect_assertions.md
```markdown
# Chai-Style Expect Assertions

Postman uses **Chai.js** expect syntax for readable assertions.

## Basic Expect Syntax
```javascript
pm.expect(value).to.<matcher>(expected);
// Examples:
pm.expect(1).to.equal(1);
pm.expect("hello").to.include("hell");
pm.expect().to.have.length(2);
```


## Common Matchers

| Type | Examples |
| :-- | :-- |
| Equal | `.equal()`, `.eql()` (deep equal) |
| Numbers | `.above(5)`, `.below(10)`, `.within(1,10)` |
| Strings | `.contain()`, `.match(/regex/)`, `.length()` |
| Arrays | `.length()`, `.include()`, `.members()` |
| Objects | `.property("key")`, `.keys("a", "b")` |

## Complete Example

```javascript
pm.test("User response validation", function () {
    const user = pm.response.json();
    
    pm.expect(user.id).to.be.a("number").above(0);
    pm.expect(user.email).to.be.a("string")
                         .match(/^[^@]+@[^@]+\.[^@]+$/);
    pm.expect(user.roles).to.be.an("array").length.above(0);
    pm.expect(user).to.have.property("createdAt");
});
```

**Pro Tip:** Chain matchers: `.to.be.a("string").length.above(5)`**

[← Previous](pm_assertions.md) | [Next → Send Request](pm_sendRequest.md)

```

## pm_sendRequest.md
```markdown
# Chain Requests with pm.sendRequest()

Make HTTP requests **from within tests** to validate dependencies or mock services.

## Basic GET Request
```javascript
pm.sendRequest({
    url: 'https://jsonplaceholder.typicode.com/users/1',
    method: 'GET'
}, function (err, response) {
    if (err) {
        console.log("Error:", err);
    } else {
        const user = response.json();
        pm.expect(user.id).to.equal(1);
        pm.environment.set("dependencyUserId", user.id);
    }
});
```


## POST Request with Auth

```javascript
// Get auth token first, then use it
pm.sendRequest({
    url: 'https://api.example.com/auth/login',
    method: 'POST',
    header: {
        'Content-Type': 'application/json'
    },
    body: {
        mode: 'raw',
        raw: JSON.stringify({
            username: 'testuser',
            password: 'testpass'
        })
    }
}, (err, res) => {
    const token = res.json().token;
    pm.environment.set("sessionToken", token);
});
```


## Async/Await Pattern

```javascript
pm.test("Chain requests with async/await", async () => {
    const authResponse = await pm.sendRequest({
        url: 'https://api.example.com/auth',
        method: 'POST',
        body: { username: 'test', password: 'pass' }
    });
    
    const token = authResponse.json().token;
    pm.environment.set("token", token);
    
    // Now use token in main request
    pm.expect(pm.response.status).to.equal(200);
});
```

**Game-changer for testing request dependencies!**

[← Previous](pm_expect_assertions.md) | [Next → Cookies/Headers](pm_cookie_headers.md)

```

## pm_cookie_headers.md
```markdown
# Cookies & Headers Management

Handle authentication cookies and custom headers programmatically.

## Working with Response Headers
```javascript
pm.test("Validate response headers", function () {
    pm.response.to.have.header("Content-Type", "application/json; charset=utf-8");
    pm.response.to.have.headerLike("X-RateLimit", "100"); // Contains match
    
    // Get header value
    const rateLimit = pm.response.headers.get("X-RateLimit-Remaining");
    pm.expect(parseInt(rateLimit)).to.be.above(0);
});
```


## Managing Cookies

```javascript
// Parse cookies from response
const cookies = pm.cookies.jar();
const responseCookies = pm.cookies.toObject();
console.log("Set cookies:", responseCookies);

// Add cookie for next request
pm.cookies.set({
    jar: pm.cookies.jar(),
    url: pm.request.url,
    name: 'sessionId',
    value: 'abc123'
});
```


## Dynamic Header Setup

```javascript
// Pre-request Script - set auth header
const token = pm.environment.get("authToken");
if (token) {
    pm.request.headers.add({
        key: 'Authorization',
        value: `Bearer ${token}`
    });
}
```

**Pro Tip:** Use `pm.request.headers.add()` in Pre-request Scripts for auth!**

[← Previous](pm_sendRequest.md) | [Next → Console](pm_console.md)

```

## pm_console.md
```markdown
# Console Logging & Debugging

`pm.console` provides powerful debugging tools visible in Postman's Console.

## Basic Logging
```javascript
console.log("Debug message");
console.info("Info message");
console.warn("Warning!");
console.error("Error details");
```


## Advanced Console Methods

```javascript
// Log objects (pretty printed)
console.log("Response:", pm.response.json());

// Table format for structured data
console.table(pm.environment.toObject());

// Group related logs
console.group("User Validation");
console.log("ID:", pm.response.json().id);
console.log("Email:", pm.response.json().email);
console.groupEnd();
```


## Complete Debug Example

```javascript
pm.test("Full debug output", function () {
    const responseData = pm.response.json();
    
    console.group(`Iteration ${pm.info.iteration}`);
    console.table({
        status: pm.response.code,
        time: pm.response.responseTime,
        size: pm.response.size(),
        url: pm.request.url
    });
    console.log("Response body:", responseData);
    console.groupEnd();
});
```


## Open Console

**View → Show Postman Console** (or Cmd+Option+C)

**Console is your best friend during test development!**

[← Previous](pm_cookie_headers.md) | [Next → Encryption](pm_encryption.md)

```

## pm_encryption.md
```markdown
# Encryption & Utilities

Postman provides crypto helpers for secure testing.

## Available Crypto Methods
```javascript
// Generate secure random values
const randomToken = pm.crypto.randomUUID();
pm.environment.set("requestId", randomToken);

// Base64 encoding/decoding
const encoded = pm.crypto.btoa("hello world");
const decoded = pm.crypto.atob(encoded);
console.log(decoded); // "hello world"

// SHA256 hashing
const hash = await pm.crypto.hash("sha256", "my secret data");
console.log(hash);
```


## Secure Token Generation

```javascript
pm.test("Generate secure test tokens", async function () {
    // UUID for unique test data
    const userToken = pm.crypto.randomUUID();
    pm.environment.set("testToken", userToken);
    
    // Hash sensitive data
    const passwordHash = await pm.crypto.hash("sha256", "userPassword123");
    
    console.log("Generated token:", userToken.substring(0, 8) + "...");
});
```


## Utility Methods

```javascript
// Generate timestamps
pm.globals.set("timestamp", Date.now());

// Environment variable utilities
const envVars = pm.environment.toObject();
console.log("Current env vars:", Object.keys(envVars));
```

**Use `pm.crypto.randomUUID()` for unique test identifiers!**

[← Previous](pm_console.md) | [Next → Custom Functions](pm_custom_functions.md)

```

## pm_custom_functions.md
```markdown
# Custom Helper Functions

Write reusable functions within your test scripts for cleaner code.

## API Validation Helper
```javascript
// Helper function at top of Tests tab
function validateUserResponse(user) {
    pm.expect(user).to.be.an("object");
    pm.expect(user.id).to.be.a("number").above(0);
    pm.expect(user.email).to.match(/^[^@]+@[^@]+\.[^@]+$/);
    pm.expect(user.active).to.be.true;
    return user.id;
}

// Usage in test
pm.test("Validate user with helper", function () {
    const user = pm.response.json();
    const userId = validateUserResponse(user);
    pm.environment.set("currentUserId", userId);
});
```


## Request Chaining Helper

```javascript
async function createAndValidateUser(userData) {
    // 1. Create user
    const createRes = await pm.sendRequest({
        url: `${pm.environment.get("baseUrl")}/users`,
        method: "POST",
        body: userData
    });
    
    // 2. Validate creation
    pm.expect(createRes.response.code).to.equal(201);
    const newUser = createRes.response.json();
    
    // 3. Verify user exists
    const getRes = await pm.sendRequest({
        url: `${pm.environment.get("baseUrl")}/users/${newUser.id}`,
        method: "GET"
    });
    
    pm.expect(getRes.response.code).to.equal(200);
    return newUser.id;
}

// Usage
pm.test("Full user lifecycle", async function () {
    const userId = await createAndValidateUser({
        name: "Test User",
        email: `user${Date.now()}@test.com`
    });
});
```

**DRY principle: Don't Repeat Yourself with helper functions!**

[← Previous](pm_encryption.md) | [Next → Practical Examples](pm_practical_examples.md)

```

## pm_practical_examples.md
```markdown
# Practical End-to-End Examples

Combine everything for real-world testing workflows.

## Example 1: Complete User Journey
```javascript
// Pre-request Script - setup
pm.test("Complete user registration flow", async function () {
    // 1. Register new user
    const regData = {
        name: `TestUser${Date.now()}`,
        email: `test${Date.now()}@example.com`,
        password: "SecurePass123!"
    };
    
    const regRes = await pm.sendRequest({
        url: pm.environment.get("baseUrl") + "/register",
        method: "POST",
        body: regData
    });
    
    pm.expect(regRes.response.code).to.equal(201);
    const user = regRes.response.json();
    pm.environment.set("testUserId", user.id);
    
    // 2. Login
    const loginRes = await pm.sendRequest({
        url: pm.environment.get("baseUrl") + "/login",
        method: "POST",
        body: {
            email: regData.email,
            password: regData.password
        }
    });
    
    const token = loginRes.response.json().token;
    pm.environment.set("authToken", token);
    
    // 3. Verify main request used token correctly
    pm.expect(pm.response.code).to.equal(200);
    console.log("✅ Full user flow passed!");
});
```


## Example 2: Data-Driven Validation

```javascript
// CSV data: name,email,expectedStatus
pm.test("Data-driven user validation", function () {
    const expectedName = pm.iterationData.get("name");
    const expectedEmail = pm.iterationData.get("email");
    
    const responseUser = pm.response.json();
    
    pm.expect(responseUser.name).to.equal(expectedName);
    pm.expect(responseUser.email).to.equal(expectedEmail);
    
    console.table({
        iteration: pm.info.iteration,
        expected: expectedEmail,
        actual: responseUser.email,
        passed: responseUser.email === expectedEmail
    });
});
```

**Real tests chain requests, validate data, and use variables intelligently!**

[← Previous](pm_custom_functions.md) | [Next → Resources](resources.md)

```

## resources.md
```markdown
# Resources & Further Reading

## Official Documentation
- [Postman Sandbox Reference](https://learning.postman.com/docs/writing-scripts/script-reference/)
- [pm.sendRequest](https://learning.postman.com/docs/sending-requests/variables/#using-pm-sendrequest-in-pre-request-scripts-or-tests)
- [Test Examples](https://learning.postman.com/docs/writing-scripts/test-scripts/)

## Chai.js Assertions (used by pm.expect)
- [Chai Documentation](https://www.chaijs.com/api/bdd/)

## Community Resources
- [Postman Public Workspaces](https://www.postman.com/postman/workspace/postman-public-workspace-team/collection/8854915-4d0d9a1e-4b15-4c1e-97b0-617d5e8f4b6a)
- [Postman YouTube Channel](https://www.youtube.com/c/PostmanAPIPlatform)

## Example APIs for Practice
```

https://jsonplaceholder.typicode.com  (Fake REST API)
https://reqres.in                    (User management API)
https://gorest.co.in                 (Public API with auth)

```

## Quick Cheatsheet
```

pm.environment.set/get("key", value)
pm.response.to.have.status(200)
pm.expect(value).to.equal(expected)
pm.sendRequest({url, method})
pm.console.log("debug")

```

**Happy testing! 🚀**

[← Previous](pm_practical_examples.md) | [Back to Index](index.md)
```


## cheatsheet.md

```markdown
# PM Library Cheatsheet

## Variables
```javascript
pm.environment.set/get/unset("key", value)
pm.collectionVariables.set/get("key")
pm.variables.set/get("localVar")
pm.globals.set/get("globalVar")
```


## Response

```javascript
pm.response.to.have.status(200)
pm.response.json().path.to.value
pm.response.headers.get("header-name")
pm.response.responseTime < 500
```


## Assertions

```javascript
pm.test("name", () => { ... })
pm.expect(value).to.equal(expected)
pm.expect(arr).to.have.length(3)
pm.expect(obj).to.have.property("key")
```


## Requests \& Utilities

```javascript
await pm.sendRequest({url: "...", method: "POST"})
pm.crypto.randomUUID()
pm.console.table(data)
pm.info.iteration
```

