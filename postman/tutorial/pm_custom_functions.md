# Custom Helper Functions

In complex Postman collections, you might find yourself writing the same code over and over. You can write helper functions to keep your scripts clean and modular.

## Scope of Functions
Functions defined in a script are only available within that specific script execution. If you need a function across multiple requests, you have two options:
1.  Add it to the **Collection Pre-request Script**.
2.  Store it as a variable (Advanced).

## Example: Data Formatting Helper
```javascript
// Function definition
function formatDate(date) {
    return date.toISOString().split('T')[0];
}

// Usage
const today = new Date();
pm.variables.set("request_date", formatDate(today));
```

## Advanced: Sharing Functions via Variables
You can stringify a function and store it in a variable, then `eval()` it in other requests.

**1. In the Collection Pre-request Script:**
```javascript
const helpers = {
    validateUser: function(user) {
        pm.test("User has required fields", () => {
            pm.expect(user).to.have.all.keys('id', 'name', 'email');
        });
    }
};

// Store it as a string
pm.variables.set("utils", `(${helpers.toString()})`);
```

**2. In any Request Test script:**
```javascript
const utils = eval(pm.variables.get("utils"));
const userData = pm.response.json();

utils.validateUser(userData);
```

## Pro Tip
Keep shared functions simple. If they get too complex, it might be better to manage your API testing through a framework like Newman and separate JS files.

---
[← Previous](pm_encryption.md) | [Next →](pm_practical_examples.md)
