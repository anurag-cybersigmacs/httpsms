import { test, before, after, beforeEach } from 'node:test'
import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import {
  SigmaMsg,
  AuthenticationError,
  ForbiddenError,
  ValidationError,
  RateLimitError,
  ConnectionError,
  SigmaMsgError,
} from '../sigmamsg.mjs'

// A fake SigmaMsg API. Each test sets `respond` and reads `requests`.
let server
let baseUrl
let requests = []
let respond = () => ({ status: 200, body: { status: 'success', data: {} } })

before(async () => {
  server = createServer((req, res) => {
    let raw = ''
    req.on('data', (chunk) => (raw += chunk))
    req.on('end', () => {
      const request = {
        method: req.method,
        url: req.url,
        headers: req.headers,
        body: raw ? JSON.parse(raw) : undefined,
      }
      requests.push(request)
      const answer = respond(request, requests.length)
      res.writeHead(answer.status, { 'Content-Type': 'application/json', ...(answer.headers ?? {}) })
      res.end(answer.body === undefined ? '' : JSON.stringify(answer.body))
    })
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  baseUrl = `http://127.0.0.1:${server.address().port}`
})

after(() => server.close())

beforeEach(() => {
  requests = []
  respond = () => ({ status: 200, body: { status: 'success', data: { id: 'm1' } } })
})

const client = (options = {}) => new SigmaMsg({ apiKey: 'sk_test', baseUrl, ...options })

test('send posts to and content with the API key and an idempotency key', async () => {
  const message = await client().send('+971500000000', 'Hello')
  assert.deepEqual(message, { id: 'm1' })
  assert.equal(requests.length, 1)
  const [request] = requests
  assert.equal(request.method, 'POST')
  assert.equal(request.url, '/v1/messages/send')
  assert.equal(request.headers['x-api-key'], 'sk_test')
  assert.match(request.headers['idempotency-key'], /^[0-9a-f-]{36}$/)
  assert.match(request.headers['user-agent'], /^sigmamsg-node\//)
  assert.deepEqual(request.body, { to: '+971500000000', content: 'Hello' })
})

test('send passes the options', async () => {
  const sendAt = new Date('2026-01-01T09:00:00Z')
  await client().send('+971500000000', 'Hello', {
    from: '+971501110000',
    requestId: 'order-1',
    sendAt,
    idempotencyKey: 'order-1-shipped',
  })
  const [request] = requests
  assert.equal(request.headers['idempotency-key'], 'order-1-shipped')
  assert.deepEqual(request.body, {
    to: '+971500000000',
    content: 'Hello',
    from: '+971501110000',
    request_id: 'order-1',
    send_at: '2026-01-01T09:00:00.000Z',
  })
})

test('a string is the API key', () => {
  assert.equal(new SigmaMsg('sk_abc').apiKey, 'sk_abc')
  assert.throws(() => new SigmaMsg({}), SigmaMsgError)
})

test('sendTemplate sends the template and the values as text', async () => {
  await client().sendTemplate('+971500000000', 'order-shipped', { name: 'Asha', total: 42 })
  assert.deepEqual(requests[0].body, {
    to: '+971500000000',
    template: 'order-shipped',
    variables: { name: 'Asha', total: '42' },
  })
})

test('sendBulk and sendBulkTemplate call bulk-send', async () => {
  await client().sendBulk(['+971500000000', '+971500000001'], 'Hi')
  await client().sendBulkTemplate(['+971500000000'], 'promo', { code: 'X' })
  assert.equal(requests[0].url, '/v1/messages/bulk-send')
  assert.deepEqual(requests[0].body, { to: ['+971500000000', '+971500000001'], content: 'Hi' })
  assert.deepEqual(requests[1].body, { to: ['+971500000000'], template: 'promo', variables: { code: 'X' } })
})

test('sendOtp maps the options to the API fields', async () => {
  await client().sendOtp('+971500000000', { length: 4, expiresIn: 120, maxAttempts: 3, template: 'login-code' })
  assert.equal(requests[0].url, '/v1/otp/send')
  assert.deepEqual(requests[0].body, {
    to: '+971500000000',
    template: 'login-code',
    length: 4,
    expires_in: 120,
    max_attempts: 3,
  })
  assert.ok(requests[0].headers['idempotency-key'])
})

test('verifyOtp accepts a number and a code, or an id', async () => {
  respond = () => ({ status: 200, body: { status: 'success', data: { verified: true } } })
  const result = await client().verifyOtp('+971500000000', '123456')
  assert.equal(result.verified, true)
  await client().verifyOtp({ id: 'otp-1', code: 123456 })
  assert.deepEqual(requests[0].body, { to: '+971500000000', code: '123456' })
  assert.deepEqual(requests[1].body, { id: 'otp-1', code: '123456' })
  assert.equal(requests[0].headers['idempotency-key'], undefined)
})

test('getMessage, project, templates and report use GET', async () => {
  await client().getMessage('a b')
  await client().project()
  await client().templates()
  await client().report({ days: 7, owner: '+971501110000' })
  assert.deepEqual(
    requests.map((r) => `${r.method} ${r.url}`),
    [
      'GET /v1/messages/a%20b',
      'GET /v1/projects/current',
      'GET /v1/templates',
      'GET /v1/reports?days=7&owner=%2B971501110000',
    ],
  )
})

test('errors have their own class', async () => {
  const cases = [
    [401, AuthenticationError],
    [403, ForbiddenError],
    [422, ValidationError],
  ]
  for (const [status, ErrorClass] of cases) {
    respond = () => ({ status, body: { status: 'error', message: `failed ${status}`, data: { to: ['wrong'] } } })
    await assert.rejects(client().send('+971500000000', 'Hi'), (error) => {
      assert.ok(error instanceof ErrorClass)
      assert.ok(error instanceof SigmaMsgError)
      assert.equal(error.status, status)
      assert.equal(error.message, `failed ${status}`)
      return true
    })
  }
  respond = () => ({ status: 422, body: { status: 'error', message: 'bad', data: { to: ['The to field is required'] } } })
  await assert.rejects(client().send('', 'Hi'), (error) => {
    assert.deepEqual(error.errors, { to: ['The to field is required'] })
    return true
  })
})

test('a rate limit error has retryAfter and is not retried', async () => {
  respond = () => ({
    status: 429,
    headers: { 'Retry-After': '18' },
    body: { status: 'error', message: 'too many', data: { retry_after: 18 } },
  })
  await assert.rejects(client().send('+971500000000', 'Hi'), (error) => {
    assert.ok(error instanceof RateLimitError)
    assert.equal(error.retryAfter, 18)
    return true
  })
  assert.equal(requests.length, 1)
})

test('a send is retried after 503 with the same idempotency key', async () => {
  respond = (request, count) =>
    count === 1
      ? { status: 503, body: { status: 'error', message: 'unavailable' } }
      : { status: 200, body: { status: 'success', data: { id: 'm2' } } }
  const message = await client().send('+971500000000', 'Hi')
  assert.equal(message.id, 'm2')
  assert.equal(requests.length, 2)
  assert.equal(requests[0].headers['idempotency-key'], requests[1].headers['idempotency-key'])
})

test('a request still running (409) is tried again', async () => {
  respond = (request, count) =>
    count < 3
      ? { status: 409, body: { status: 'error', message: 'still running' } }
      : { status: 200, body: { status: 'success', data: { id: 'm3' } } }
  const message = await client().send('+971500000000', 'Hi')
  assert.equal(message.id, 'm3')
  assert.equal(requests.length, 3)
})

test('verifyOtp is never retried', async () => {
  respond = () => ({ status: 503, body: { status: 'error', message: 'unavailable' } })
  await assert.rejects(client().verifyOtp('+971500000000', '123456'), SigmaMsgError)
  assert.equal(requests.length, 1)
})

test('a server which cannot be reached throws ConnectionError', async () => {
  const sms = new SigmaMsg({ apiKey: 'sk_test', baseUrl: 'http://127.0.0.1:1', maxRetries: 0 })
  await assert.rejects(sms.send('+971500000000', 'Hi'), ConnectionError)
})

test('a slow answer throws ConnectionError after the timeout', async () => {
  const slow = createServer(() => {})
  await new Promise((resolve) => slow.listen(0, '127.0.0.1', resolve))
  const sms = new SigmaMsg({
    apiKey: 'sk_test',
    baseUrl: `http://127.0.0.1:${slow.address().port}`,
    timeout: 100,
    maxRetries: 0,
  })
  await assert.rejects(sms.getMessage('m1'), (error) => {
    assert.ok(error instanceof ConnectionError)
    assert.match(error.message, /did not answer within 100 ms/)
    return true
  })
  slow.closeAllConnections()
  slow.close()
})
