# Making Requests with `pm.sendRequest`

Sometimes you need to call an API *inside* your script. This is common for:
- Fetching a setup token before a request.
- Cleaning up data after a test.
- Chaining multiple requests.

## Basic GET Request

```javascript
pm.sendRequest("https://postman-echo.com/get", function (err, response) {
    if (err) {
        console.error(err);
    } else {
        console.log("Status Code:", response.code);
        console.log("Body:", response.json());
    }
});
```

## Complex POST Request (with JSON body and Headers)

```javascript
const echoPostRequest = {
  url: 'https://postman-echo.com/post',
  method: 'POST',
  header: {
    'Content-Type': 'application/json',
    'X-Custom-Header': 'PostmanTutorial'
  },
  body: {
    mode: 'raw',
    raw: JSON.stringify({ name: 'Tutorial User', action: 'Testing' })
  }
};

pm.sendRequest(echoPostRequest, (err, res) => {
    pm.test("Echo API responded with correct name", () => {
        pm.expect(res.json().data.name).to.eql("Tutorial User");
    });
});
```

## Pro Tip: Async Handling
`pm.sendRequest` is asynchronous. If you define tests inside the callback, they will run when the response returns. However, avoid deep "callback hell" by keeping your internal logic simple.

---
[← Previous](pm_expect_assertions.md) | [Next →](pm_cookie_headers.md)
