# Introduction to the Postman PM Library

The Postman Sandbox is a powerful JavaScript execution environment that allows you to add dynamic behavior to your API requests. At the heart of this environment is the `pm` object.

## What is the PM Library?

The `pm` library (often referred to as the Postman Sandbox API) is a collection of JavaScript objects and methods provided by Postman. It gives you programmatic access to:

*   **Variables:** Get and set values at different scopes (global, environment, collection).
*   **Request & Response:** Inspect the outgoing request and the incoming response.
*   **Testing:** Write assertions to validate API behavior.
*   **Workflows:** Control the execution flow of your collections.
*   **Utilities:** Perform common tasks like sending additional requests or encoding data.

## Where does it run?

You can use the `pm` object in two main places within a Postman request:

1.  **Pre-request Scripts:** Runs *before* the request is sent. Useful for setting dynamic variables or calculating signatures.
2.  **Tests:** Runs *after* the response is received. Used for validating the response data and status codes.

## Why use it?

Instead of manually checking every API response, you can automate your quality assurance. The `pm` library allows you to:
*   Ensure your API returns the correct data structure.
*   Verify performance (e.g., response time < 200ms).
*   Chain requests by extracting data from one response and using it in the next.

---
[Home (Index)](index.md) | [Next →](pm_object.md)
