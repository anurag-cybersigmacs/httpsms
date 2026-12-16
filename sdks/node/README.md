# SigmaMsg for Node.js

One file, no dependencies, Node.js 18 or newer. Download
[sigmamsg.mjs](https://sms.cybersigmacs.com/sdks/node/sigmamsg.mjs) and
[sigmamsg.d.mts](https://sms.cybersigmacs.com/sdks/node/sigmamsg.d.mts), or copy this folder into your project.

```js
import { SigmaMsg, RateLimitError } from './sigmamsg.mjs'

const sms = new SigmaMsg({ apiKey: process.env.SIGMAMSG_API_KEY, baseUrl: 'https://sms.cybersigmacs.com' })

await sms.send('+971500000000', 'Your order is on the way')
await sms.send('+971500000000', 'Your order is on the way', { idempotencyKey: 'order-1042-shipped' })
await sms.sendTemplate('+971500000000', 'order-shipped', { name: 'Sara', order: '1042' })
await sms.sendBulk(['+971500000000', '+971500000001'], 'We are open on Friday')

const otp = await sms.sendOtp('+971500000000', { length: 6, expiresIn: 300 })
const result = await sms.verifyOtp('+971500000000', '123456')
if (result.verified) {
  // log the user in
}

try {
  await sms.send('+971500000000', 'Hi')
} catch (error) {
  if (error instanceof RateLimitError) console.log(`try again in ${error.retryAfter} seconds`)
}
```

Options of the client: `apiKey`, `baseUrl`, `timeout` (milliseconds, 30000), `maxRetries` (2) and `fetch`.
See https://sms.cybersigmacs.com/docs for every field.
