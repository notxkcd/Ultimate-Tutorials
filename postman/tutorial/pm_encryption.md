# Utilities and Crypto

Postman includes a few built-in libraries for handling data, specifically **CryptoJS** for hashing and encryption.

## Using CryptoJS
You don't need to import it; it's available globally in the sandbox.

### MD5 and SHA-256 Hashing
Commonly used for API signatures.

```javascript
const message = "mySecretMessage";

// Create MD5 Hash
const md5Hash = CryptoJS.MD5(message).toString();
console.log("MD5:", md5Hash);

// Create SHA-256 Hash
const sha256Hash = CryptoJS.SHA256(message).toString();
console.log("SHA-256:", sha256Hash);
```

### Base64 Encoding/Decoding
```javascript
// Encode
const rawStr = "username:password";
const encoded = CryptoJS.enc.Utf8.parse(rawStr);
const base64 = CryptoJS.enc.Base64.stringify(encoded);
console.log("Base64 Auth:", base64);
```

## Utility: `pm.util`
Postman provides `pm.util.guid()` to generate unique identifiers.

```javascript
// Generate a unique transaction ID
const transactionId = pm.util.guid();
pm.variables.set("tx_id", transactionId);
```

---
[← Previous](pm_console.md) | [Next →](pm_custom_functions.md)
