# Working with Variables

Variables are essential for creating flexible, reusable requests. Postman provides several scopes, and the `pm` library gives you the tools to manage them programmatically.

## Variable Scopes

1.  **Global:** Available everywhere.
2.  **Collection:** Available to all requests in a specific collection.
3.  **Environment:** Available when a specific environment is selected.
4.  **Data:** From external CSV/JSON files during a runner execution.
5.  **Local (Script):** Temporary variables that only exist during a single request execution.

## Getting and Setting Values

### The `pm.variables` Object
This is the "smart" way to get variables. It looks through the scopes in order (Local -> Data -> Environment -> Collection -> Global) and returns the first value it finds.

```javascript
// Get a variable (searches all scopes)
let apiKey = pm.variables.get("api_key");

// Set a local (temporary) variable
pm.variables.set("temp_token", "abc-123");
```

### Environment Variables
Used for values that change between setups (e.g., `base_url` for Dev vs. Production).

```javascript
// Set an environment variable
pm.environment.set("current_user_id", 42);

// Get an environment variable
let baseUrl = pm.environment.get("base_url");

// Unset/Clear an environment variable
pm.environment.unset("temp_data");
```

### Global Variables
Used for values that are truly universal across your Postman workspace.

```javascript
pm.globals.set("workspace_name", "QA Testing");
let globalId = pm.globals.get("admin_id");
```

## Real-World Example: Dynamic Token Update

Imagine an API that returns a new session token. You can capture it and update your environment automatically:

```javascript
// In the Tests tab
const response = pm.response.json();
const newToken = response.access_token;

// Save it for the next request
pm.environment.set("auth_token", newToken);
console.log("Token updated successfully!");
```

---
[← Previous](pm_object.md) | [Next →](pm_request_response.md)
