export declare const VERSION: string
export declare const DEFAULT_BASE_URL: string

export interface SigmaMsgOptions {
  /** The API key of your project. It starts with sk_. */
  apiKey: string
  /** The address of your SigmaMsg server. */
  baseUrl?: string
  /** Milliseconds to wait for an answer. 30000 by default. */
  timeout?: number
  /** How often a failed request is tried again when that is safe. 2 by default. */
  maxRetries?: number
  /** Your own fetch function, for example for a proxy. */
  fetch?: typeof fetch
}

export interface SendOptions {
  /** The phone which must send it. Leave it out and SigmaMsg picks one. */
  from?: string
  /** Send it later. */
  sendAt?: Date | string
  /** Your own ID, returned in every webhook event of the message. */
  requestId?: string
  /** The same key never sends twice. A new key is made when it is not set. */
  idempotencyKey?: string
  /** URLs of MMS attachments. */
  attachments?: string[]
  /** The content is already encrypted. */
  encrypted?: boolean
}

export interface OtpOptions {
  from?: string
  /** Your own text. It must contain {{code}}. */
  content?: string
  /** A template which contains {{code}}. */
  template?: string
  variables?: Record<string, string | number>
  /** 4 to 10 digits, 6 by default. */
  length?: number
  /** Seconds, 30 to 3600, 300 by default. */
  expiresIn?: number
  /** Wrong codes allowed, 1 to 10, 5 by default. */
  maxAttempts?: number
  idempotencyKey?: string
}

export type MessageStatus =
  | 'pending'
  | 'scheduled'
  | 'sending'
  | 'sent'
  | 'delivered'
  | 'failed'
  | 'expired'
  | 'received'

export interface Message {
  id: string
  project_id: string | null
  request_id: string | null
  owner: string
  contact: string
  content: string
  status: MessageStatus
  sim: string
  auto_routed: boolean
  failure_reason: string | null
  created_at: string
  updated_at: string
  [key: string]: unknown
}

export interface OtpSent {
  id: string
  to: string
  expires_at: string
  /** The message with the code. The code itself is hidden. */
  message: Message
}

export interface OtpVerifyResult {
  id: string
  verified: boolean
  status: 'pending' | 'verified' | 'expired' | 'blocked'
  attempts_left: number
  expires_at: string
  message: string
}

export interface MessageTemplate {
  id: string
  name: string
  content: string
  variables: string[]
  created_at: string
  updated_at: string
}

export interface Project {
  id: string
  name: string
  /** The first characters of the API key, to recognise it. */
  key_prefix: string
  scope: 'send' | 'full'
  allowed_ips: string[]
  /** The phones the project can send from. Empty means every phone of the account. */
  phone_numbers: string[]
  rate_limit_per_minute: number
  daily_limit: number
  is_active: boolean
  last_used_at: string | null
  last_used_ip: string | null
  messages_today: number
  created_at: string
  updated_at: string
}

export interface ProjectPhone {
  phone_number: string
  online: boolean
  last_heartbeat: string | null
  sent_today: number
  in_flight: number
  /** The daily SMS limit of the SIM plan, 0 when there is none. */
  daily_limit: number
}

export interface CurrentProject {
  project: Project
  phones: ProjectPhone[]
}

export declare class SigmaMsgError extends Error {
  /** The HTTP status code, or 0 when the API could not be reached. */
  readonly status: number
  /** The data field of the error response. */
  readonly data: unknown
  /** Seconds to wait before trying again, when the API says so. */
  readonly retryAfter: number | null
}
export declare class AuthenticationError extends SigmaMsgError {}
export declare class ForbiddenError extends SigmaMsgError {}
export declare class NotFoundError extends SigmaMsgError {}
export declare class ConflictError extends SigmaMsgError {}
export declare class ValidationError extends SigmaMsgError {
  readonly errors: Record<string, string[]>
}
export declare class RateLimitError extends SigmaMsgError {}
export declare class ConnectionError extends SigmaMsgError {}

export declare class SigmaMsg {
  constructor(options: string | SigmaMsgOptions)
  readonly baseUrl: string
  send(to: string, content: string, options?: SendOptions): Promise<Message>
  sendTemplate(
    to: string,
    template: string,
    variables?: Record<string, string | number>,
    options?: SendOptions,
  ): Promise<Message>
  sendBulk(to: string[], content: string, options?: SendOptions): Promise<Message[]>
  sendBulkTemplate(
    to: string[],
    template: string,
    variables?: Record<string, string | number>,
    options?: SendOptions,
  ): Promise<Message[]>
  sendOtp(to: string, options?: OtpOptions): Promise<OtpSent>
  verifyOtp(to: string, code: string): Promise<OtpVerifyResult>
  verifyOtp(params: { id?: string; to?: string; code: string }): Promise<OtpVerifyResult>
  getMessage(id: string): Promise<Message>
  templates(): Promise<MessageTemplate[]>
  /** The project of the API key, with the phones it can send from. */
  project(): Promise<CurrentProject>
  report(options?: { days?: number; owner?: string }): Promise<Record<string, unknown>>
  request<T = unknown>(
    method: string,
    path: string,
    options?: {
      body?: unknown
      query?: Record<string, string | number>
      idempotencyKey?: string
      retry?: boolean
    },
  ): Promise<T>
}

export default SigmaMsg
