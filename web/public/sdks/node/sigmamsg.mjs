// SigmaMsg SDK for Node.js 18 or newer. One file, no dependencies.
//
//   import { SigmaMsg } from './sigmamsg.mjs'
//   const sms = new SigmaMsg({ apiKey: process.env.SIGMAMSG_API_KEY })
//   await sms.send('+971500000000', 'Hello from SigmaMsg')

import { randomUUID } from 'node:crypto'

export const VERSION = '1.0.0'
export const DEFAULT_BASE_URL = 'https://sms.cybersigmacs.com'

/** The base class of every error the SDK throws. */
export class SigmaMsgError extends Error {
  constructor(message, { status = 0, data = null, retryAfter = null, cause } = {}) {
    super(message, cause ? { cause } : undefined)
    this.name = new.target.name
    /** The HTTP status code, or 0 when the API could not be reached. */
    this.status = status
    /** The `data` field of the error response. */
    this.data = data
    /** Seconds to wait before trying again, when the API says so. */
    this.retryAfter = retryAfter
  }
}

/** 401: the API key is missing or wrong. */
export class AuthenticationError extends SigmaMsgError {}

/** 403: the key is disabled, not allowed from this IP address, or cannot call this endpoint. */
export class ForbiddenError extends SigmaMsgError {}

/** 404: the message, template or code does not exist. */
export class NotFoundError extends SigmaMsgError {}

/** 409: a request with the same Idempotency-Key is still running. */
export class ConflictError extends SigmaMsgError {}

/** 422: a field is wrong. `errors` has the problems of each field. */
export class ValidationError extends SigmaMsgError {
  /** @returns {Record<string, string[]>} */
  get errors() {
    return this.data && typeof this.data === 'object' ? this.data : {}
  }
}

/** 429: a limit was reached. Wait `retryAfter` seconds. */
export class RateLimitError extends SigmaMsgError {}

/** The API could not be reached or did not answer in time. */
export class ConnectionError extends SigmaMsgError {}

const ERRORS = {
  401: AuthenticationError,
  403: ForbiddenError,
  404: NotFoundError,
  409: ConflictError,
  422: ValidationError,
  429: RateLimitError,
}

// Statuses which mean the request did not reach the API, or the API asks to try again.
const RETRY_STATUSES = new Set([409, 502, 503, 504])

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

export class SigmaMsg {
  /**
   * @param {string | {apiKey: string, baseUrl?: string, timeout?: number, maxRetries?: number, fetch?: typeof fetch}} options
   *   The API key of your project, or the options.
   */
  constructor(options) {
    const config = typeof options === 'string' ? { apiKey: options } : { ...options }
    if (!config.apiKey) {
      throw new SigmaMsgError('An API key is required. Create one on the Projects page.')
    }
    this.apiKey = config.apiKey
    this.baseUrl = String(config.baseUrl || DEFAULT_BASE_URL).replace(/\/+$/, '')
    this.timeout = config.timeout ?? 30_000
    this.maxRetries = config.maxRetries ?? 2
    this.fetch = config.fetch ?? globalThis.fetch
    if (typeof this.fetch !== 'function') {
      throw new SigmaMsgError('fetch is not available. Use Node.js 18 or newer.')
    }
  }

  /**
   * Send an SMS. SigmaMsg picks the phone unless `from` is set.
   * @param {string} to The phone number in international format, for example +971500000000.
   * @param {string} content The text of the message.
   * @param {SendOptions} [options]
   */
  async send(to, content, options = {}) {
    return this.#post('/v1/messages/send', { to, content, ...messageFields(options) }, options)
  }

  /**
   * Send an SMS made from a template.
   * @param {string} to
   * @param {string} template The name of the template, for example order-shipped.
   * @param {Record<string, string>} [variables] The values of the variables in the template.
   * @param {SendOptions} [options]
   */
  async sendTemplate(to, template, variables = {}, options = {}) {
    return this.#post(
      '/v1/messages/send',
      { to, template, variables: stringValues(variables), ...messageFields(options) },
      options,
    )
  }

  /**
   * Send the same text to up to 1000 phone numbers.
   * @param {string[]} to
   * @param {string} content
   * @param {SendOptions} [options]
   */
  async sendBulk(to, content, options = {}) {
    return this.#post('/v1/messages/bulk-send', { to, content, ...messageFields(options) }, options)
  }

  /**
   * Send a template to up to 1000 phone numbers.
   * @param {string[]} to
   * @param {string} template
   * @param {Record<string, string>} [variables]
   * @param {SendOptions} [options]
   */
  async sendBulkTemplate(to, template, variables = {}, options = {}) {
    return this.#post(
      '/v1/messages/bulk-send',
      { to, template, variables: stringValues(variables), ...messageFields(options) },
      options,
    )
  }

  /**
   * Send a one-time password. SigmaMsg creates the code and checks it with verifyOtp.
   * @param {string} to
   * @param {OtpOptions} [options]
   */
  async sendOtp(to, options = {}) {
    const body = { to }
    if (options.from) body.from = options.from
    if (options.content) body.content = options.content
    if (options.template) body.template = options.template
    if (options.variables) body.variables = stringValues(options.variables)
    if (options.length) body.length = options.length
    if (options.expiresIn) body.expires_in = options.expiresIn
    if (options.maxAttempts) body.max_attempts = options.maxAttempts
    return this.#post('/v1/otp/send', body, options)
  }

  /**
   * Check the code a user entered. The result has `verified: true` when the code is correct.
   * @param {string | {to?: string, id?: string, code: string}} to The phone number, or `{ id, code }`.
   * @param {string} [code]
   */
  async verifyOtp(to, code) {
    const body = typeof to === 'object' && to !== null ? { ...to } : { to, code }
    for (const key of Object.keys(body)) {
      if (body[key] === undefined || body[key] === null || body[key] === '') delete body[key]
    }
    body.code = String(body.code ?? '')
    // A verify request is not retried: every try counts as an attempt.
    return this.request('POST', '/v1/otp/verify', { body, retry: false })
  }

  /** Get a message and its status. */
  async getMessage(id) {
    return this.request('GET', `/v1/messages/${encodeURIComponent(id)}`)
  }

  /** The templates of your account. */
  async templates() {
    return this.request('GET', '/v1/templates')
  }

  /** The project of the API key, with the phones it can send from. */
  async project() {
    return this.request('GET', '/v1/projects/current')
  }

  /**
   * The number of sent, delivered and failed messages per day, project and phone.
   * @param {{days?: number, owner?: string}} [options]
   */
  async report(options = {}) {
    const query = {}
    if (options.days) query.days = options.days
    if (options.owner) query.owner = options.owner
    return this.request('GET', '/v1/reports', { query })
  }

  /**
   * Call any endpoint of the API. Returns the `data` field of the response.
   * @param {string} method
   * @param {string} path For example /v1/messages/send
   * @param {{body?: unknown, query?: Record<string, string|number>, idempotencyKey?: string, retry?: boolean}} [options]
   */
  async request(method, path, options = {}) {
    const url = new URL(this.baseUrl + path)
    for (const [key, value] of Object.entries(options.query ?? {})) {
      url.searchParams.set(key, String(value))
    }
    const headers = {
      'x-api-key': this.apiKey,
      Accept: 'application/json',
      'User-Agent': `sigmamsg-node/${VERSION}`,
    }
    if (options.body !== undefined) headers['Content-Type'] = 'application/json'
    if (options.idempotencyKey) headers['Idempotency-Key'] = options.idempotencyKey

    // Only requests which cannot send a message twice are retried.
    const canRetry = options.retry ?? (method === 'GET' || Boolean(options.idempotencyKey))
    const attempts = canRetry ? this.maxRetries + 1 : 1
    let lastError
    for (let attempt = 0; attempt < attempts; attempt++) {
      if (attempt > 0) await sleep(backoff(attempt, lastError?.retryAfter))
      try {
        return await this.#call(method, url, headers, options.body)
      } catch (error) {
        lastError = error
        const retryable =
          error instanceof ConnectionError ||
          (error instanceof SigmaMsgError && RETRY_STATUSES.has(error.status))
        if (!retryable || attempt === attempts - 1) throw error
      }
    }
    throw lastError
  }

  async #post(path, body, options) {
    return this.request('POST', path, {
      body,
      idempotencyKey: options.idempotencyKey || randomUUID(),
    })
  }

  async #call(method, url, headers, body) {
    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), this.timeout)
    let response
    try {
      response = await this.fetch(url, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
        signal: controller.signal,
      })
    } catch (error) {
      throw new ConnectionError(
        controller.signal.aborted
          ? `SigmaMsg did not answer within ${this.timeout} ms`
          : `Cannot reach SigmaMsg at ${this.baseUrl}: ${error.message}`,
        { cause: error },
      )
    } finally {
      clearTimeout(timer)
    }

    const text = await response.text()
    let payload = null
    try {
      payload = text ? JSON.parse(text) : null
    } catch {
      payload = null
    }

    if (response.ok) {
      return payload && typeof payload === 'object' && 'data' in payload ? payload.data : payload
    }

    const retryAfterHeader = Number(response.headers.get('retry-after'))
    const retryAfter =
      payload?.data?.retry_after ?? (Number.isFinite(retryAfterHeader) && retryAfterHeader > 0 ? retryAfterHeader : null)
    const ErrorClass = ERRORS[response.status] ?? SigmaMsgError
    throw new ErrorClass(payload?.message || `SigmaMsg returned HTTP ${response.status}`, {
      status: response.status,
      data: payload?.data ?? null,
      retryAfter,
    })
  }
}

function messageFields(options) {
  const fields = {}
  if (options.from) fields.from = options.from
  if (options.requestId) fields.request_id = options.requestId
  if (options.sendAt) {
    fields.send_at = options.sendAt instanceof Date ? options.sendAt.toISOString() : options.sendAt
  }
  if (options.attachments) fields.attachments = options.attachments
  if (options.encrypted) fields.encrypted = true
  return fields
}

function stringValues(variables) {
  return Object.fromEntries(Object.entries(variables ?? {}).map(([key, value]) => [key, String(value)]))
}

function backoff(attempt, retryAfter) {
  if (retryAfter && retryAfter <= 10) return retryAfter * 1000
  const base = 500 * 2 ** (attempt - 1)
  return base + Math.floor(Math.random() * 250)
}

/**
 * @typedef {object} SendOptions
 * @property {string} [from] The phone which must send it. Leave it out and SigmaMsg picks one.
 * @property {Date | string} [sendAt] Send it later.
 * @property {string} [requestId] Your own ID, returned in every webhook event of the message.
 * @property {string} [idempotencyKey] The same key never sends twice. A new key is made when it is not set.
 * @property {string[]} [attachments] URLs of MMS attachments.
 * @property {boolean} [encrypted] The content is already encrypted.
 */

/**
 * @typedef {object} OtpOptions
 * @property {string} [from]
 * @property {string} [content] Your own text. It must contain {{code}}.
 * @property {string} [template] A template which contains {{code}}.
 * @property {Record<string, string>} [variables]
 * @property {number} [length] 4 to 10 digits, 6 by default.
 * @property {number} [expiresIn] Seconds, 30 to 3600, 300 by default.
 * @property {number} [maxAttempts] Wrong codes allowed, 1 to 10, 5 by default.
 * @property {string} [idempotencyKey]
 */

export default SigmaMsg
