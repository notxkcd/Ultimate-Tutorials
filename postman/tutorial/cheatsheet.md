# PM Library Cheatsheet

A quick reference guide for common `pm.*` methods.

## Variables
| Command | Description |
| :--- | :--- |
| `pm.variables.get("key")` | Get variable (searches all scopes) |
| `pm.environment.set("key", "val")` | Set environment variable |
| `pm.collectionVariables.set("key", "val")` | Set collection variable |
| `pm.globals.unset("key")` | Delete global variable |

## Testing & Assertions
| Command | Description |
| :--- | :--- |
| `pm.test("Name", () => { ... })` | Create a test block |
| `pm.response.to.have.status(200)` | Check status code |
| `pm.expect(val).to.eql(expected)` | Deep equality check |
| `pm.expect(val).to.be.a("string")` | Type check |
| `pm.response.to.be.json` | Check if response is JSON |

## Request/Response
| Command | Description |
| :--- | :--- |
| `pm.response.json()` | Parse response body as JSON |
| `pm.response.responseTime` | Get response time in ms |
| `pm.request.url.toString()` | Get request URL |
| `pm.response.headers.get("Key")` | Get a response header |

## Utilities
| Command | Description |
| :--- | :--- |
| `pm.sendRequest(req, callback)` | Send an HTTP request from script |
| `pm.info.iteration` | Current iteration index |
| `console.log(obj)` | Log to Postman Console |
| `CryptoJS.MD5("str").toString()` | Generate MD5 hash |

---
[Back to Tutorial](index.md)
