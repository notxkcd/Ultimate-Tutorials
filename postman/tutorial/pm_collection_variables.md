# Collection Variables

Collection variables are scoped to a specific Postman Collection. They are great for values that are used by many requests within that collection but shouldn't necessarily be global.

## Why use Collection Variables?
- They are portable: if you share the collection, the variables go with it.
- They are more specific than Globals but less restrictive than Environments.

## Managing via Script

### Setting a Collection Variable
```javascript
pm.collectionVariables.set("version", "v2");
pm.collectionVariables.set("retry_count", 3);
```

### Getting a Collection Variable
```javascript
let ver = pm.collectionVariables.get("version");
```

### Removing Variables
```javascript
pm.collectionVariables.unset("temp_setting");
// Or clear all variables in this collection
// pm.collectionVariables.clear(); 
```

## Example: Storing a Resource ID
If you create a resource in one request and need that ID for the rest of the collection:

```javascript
// In the Tests tab of a 'Create User' request
const response = pm.response.json();
pm.collectionVariables.set("last_created_user_id", response.id);
```

---
[← Previous](pm_info.md) | [Next →](pm_environment.md)
