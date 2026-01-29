# Environments and Variables

Environments are sets of variables that allow you to switch contexts quickly (e.g., from 'Development' to 'Staging' to 'Production').

## The `pm.environment` Object

This object allows you to interact with the currently active environment.

### Basic Operations
```javascript
// Check if an environment is even selected
if (pm.environment.name) {
    console.log("Current Environment:", pm.environment.name);
}

// Set a value
pm.environment.set("server_url", "https://api.staging.example.com");

// Get a value
let url = pm.environment.get("server_url");
```

## Practical Example: Environment Switching Logic

Sometimes you might want to perform different tests based on which environment is active:

```javascript
const envName = pm.environment.name.toLowerCase();

if (envName.includes("prod")) {
    pm.test("Should NOT be in debug mode", function() {
        pm.expect(pm.response.json().debug).to.be.undefined;
    });
} else {
    console.log("Skipping production-only tests.");
}
```

## Important Note on Security
Never hardcode secrets (like API keys) in your scripts. Set them in the Environment's **Initial Value** or **Current Value** manually, and use `pm.environment.get()` to retrieve them safely.

---
[← Previous](pm_collection_variables.md) | [Next →](pm_data.md)
