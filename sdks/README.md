# SigmaMsg SDKs

Send SMS, one-time passwords and templates from your own apps through the Android phones of your SigmaMsg
account. Each SDK is one file with no dependencies.

| Language        | File                                                      | Needs              |
| --------------- | --------------------------------------------------------- | ------------------ |
| Node.js         | [node/sigmamsg.mjs](node/sigmamsg.mjs)                    | Node.js 18+        |
| Python          | [python/sigmamsg.py](python/sigmamsg.py)                  | Python 3.8+        |
| PHP and Laravel | [php/src/sigmamsg.php](php/src/sigmamsg.php)              | PHP 8.1+ with curl |
| Java            | [java/.../SigmaMsg.java](java/src/main/java/com/cybersigmacs/sigmamsg/SigmaMsg.java) | Java 11+           |

The full guide is at https://sms.cybersigmacs.com/docs and the files can be downloaded from
https://sms.cybersigmacs.com/sdks/.

## What every SDK does

- `send(to, content)`: SigmaMsg picks an online phone of the project, spreads the load and moves the message to
  another phone when one is down. Pass `from` only to force a phone.
- `sendTemplate(to, name, variables)` and `sendBulk(numbers, content)`.
- `sendOtp(to)` and `verifyOtp(to, code)`: SigmaMsg makes the code, checks it, limits wrong tries and resends.
- Every send carries an `Idempotency-Key`, so a retry never sends the SMS twice. Give your own key, for example
  `order-1042-shipped`, to make retries of your own jobs safe too.
- A request which did not reach the API (or got 409, 502, 503 or 504) is tried again with the same key. A verify
  request is never tried again, because every try counts as an attempt.
- Errors have their own classes: authentication (401), forbidden (403), not found (404), conflict (409),
  validation (422, with the problems of each field), rate limit (429, with the seconds to wait) and connection.

## API keys

Create a project on the **Projects & API Keys** page and use its key. A key with the _send_ scope can send
messages and OTP codes, read its own messages, its templates and its report, and nothing else. Keep the key on
your server: never put it in a browser or a mobile app.

## Tests

```bash
cd node && npm test
cd python && python3 -m unittest discover -s tests
cd java && javac -d out src/main/java/com/cybersigmacs/sigmamsg/SigmaMsg.java src/test/java/com/cybersigmacs/sigmamsg/SigmaMsgTest.java && java -cp out com.cybersigmacs.sigmamsg.SigmaMsgTest
```

Run `web/scripts/sync-sdks.mjs` after changing an SDK, so the files served at /sdks/ stay the same as these.
