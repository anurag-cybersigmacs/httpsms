<script setup lang="ts">
import {
  mdiBookOpenVariant,
  mdiCellphoneLink,
  mdiKeyVariant,
  mdiSend,
  mdiArrowRight,
  mdiDownload,
} from '@mdi/js'
import type { DocsSample } from '~/components/docs/DocsCode.vue'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'API docs: send SMS, OTP codes and templates - SigmaMsg',
  description:
    'Send SMS from any app with one project API key. SigmaMsg picks an online phone, moves failed messages to another phone, sends OTP codes and fills in your templates.',
  path: '/docs',
  socialTitle: 'Send SMS from any app with one API key.',
})

const config = useRuntimeConfig()
const apiBase = computed(() =>
  String(config.public.apiBaseUrl).replace(/\/$/, ''),
)

const sections = [
  { id: 'quick-start', label: 'Quick start' },
  { id: 'authentication', label: 'API keys' },
  { id: 'send', label: 'Send SMS' },
  { id: 'routing', label: 'Phones and failover' },
  { id: 'otp', label: 'OTP codes' },
  { id: 'templates', label: 'Templates' },
  { id: 'idempotency', label: 'Safe retries' },
  { id: 'limits', label: 'Limits' },
  { id: 'webhooks', label: 'Webhooks' },
  { id: 'errors', label: 'Errors' },
  { id: 'sdks', label: 'SDKs' },
  { id: 'reference', label: 'API reference' },
]

const heroLinks = [
  { id: 'quick-start', label: 'Quick start' },
  { id: 'otp', label: 'OTP codes' },
  { id: 'sdks', label: 'SDKs' },
  { id: 'reference', label: 'API reference' },
]

// Highlight the section in the middle of the screen in the side navigation.
const activeSection = ref('quick-start')
let observer: IntersectionObserver | null = null

onMounted(() => {
  if (!('IntersectionObserver' in window)) return
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) activeSection.value = entry.target.id
      }
    },
    { rootMargin: '-30% 0px -60% 0px' },
  )
  document
    .querySelectorAll<HTMLElement>('.docs-content > section[id]')
    .forEach((section) => observer?.observe(section))
})

onBeforeUnmount(() => observer?.disconnect())

function samples(
  curl: string,
  node: string,
  python: string,
  php: string,
  java: string,
): DocsSample[] {
  return [
    { id: 'curl', label: 'cURL', language: 'bash', code: curl },
    { id: 'node', label: 'Node.js', language: 'javascript', code: node },
    { id: 'python', label: 'Python', language: 'python', code: python },
    { id: 'php', label: 'PHP', language: 'php', code: php },
    { id: 'java', label: 'Java', language: 'java', code: java },
  ]
}

const sendSamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/messages/send" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "to": "+971500000000",
    "content": "Your order A-77 has shipped"
  }'`,
    `import { SigmaMsg } from './sigmamsg.mjs'

const sms = new SigmaMsg({
  apiKey: process.env.SIGMAMSG_API_KEY,
  baseUrl: '${apiBase.value}',
})

const message = await sms.send('+971500000000', 'Your order A-77 has shipped')
console.log(message.id, message.status)`,
    `import os
from sigmamsg import SigmaMsg

sms = SigmaMsg(api_key=os.environ["SIGMAMSG_API_KEY"], base_url="${apiBase.value}")

message = sms.send("+971500000000", "Your order A-77 has shipped")
print(message["id"], message["status"])`,
    `<?php
require 'sigmamsg.php';

$sms = new SigmaMsg\\Client(getenv('SIGMAMSG_API_KEY'), '${apiBase.value}');

$message = $sms->send('+971500000000', 'Your order A-77 has shipped');
echo $message['id'];`,
    `import com.cybersigmacs.sigmamsg.SigmaMsg;
import java.util.Map;

SigmaMsg sms = new SigmaMsg(System.getenv("SIGMAMSG_API_KEY"), "${apiBase.value}");

Map<String, Object> message = sms.send("+971500000000", "Your order A-77 has shipped");
System.out.println(message.get("id"));`,
  ),
)

const sendResponse = `{
  "status": "success",
  "message": "message added to queue",
  "data": {
    "id": "32343a19-da5e-4b1b-a767-3298a73703cb",
    "project_id": "6a1b0e47-8a59-4a6a-9a5c-0f1c3a3e2b10",
    "owner": "+971501110000",
    "contact": "+971500000000",
    "content": "Your order A-77 has shipped",
    "status": "pending",
    "auto_routed": true
  }
}`

const bulkSamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/messages/bulk-send" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "to": ["+971500000000", "+971500000001"],
    "content": "The store opens at 9 tomorrow"
  }'`,
    `await sms.sendBulk(['+971500000000', '+971500000001'], 'The store opens at 9 tomorrow')`,
    `sms.send_bulk(["+971500000000", "+971500000001"], "The store opens at 9 tomorrow")`,
    `$sms->sendBulk(['+971500000000', '+971500000001'], 'The store opens at 9 tomorrow');`,
    `sms.sendBulk(List.of("+971500000000", "+971500000001"), "The store opens at 9 tomorrow");`,
  ),
)

const statusSamples = computed(() =>
  samples(
    `curl "${apiBase.value}/v1/messages/32343a19-da5e-4b1b-a767-3298a73703cb" \\
  -H "x-api-key: $SIGMAMSG_API_KEY"`,
    `const message = await sms.getMessage('32343a19-da5e-4b1b-a767-3298a73703cb')`,
    `message = sms.get_message("32343a19-da5e-4b1b-a767-3298a73703cb")`,
    `$message = $sms->getMessage('32343a19-da5e-4b1b-a767-3298a73703cb');`,
    `Map<String, Object> message = sms.getMessage("32343a19-da5e-4b1b-a767-3298a73703cb");`,
  ),
)

const otpSendSamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/otp/send" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{ "to": "+971500000000" }'`,
    `const otp = await sms.sendOtp('+971500000000')
// optional: { length: 6, expiresIn: 300, maxAttempts: 5, template: 'login-code' }`,
    `otp = sms.send_otp("+971500000000")
# optional: length=6, expires_in=300, max_attempts=5, template="login-code"`,
    `$otp = $sms->sendOtp('+971500000000');
// optional: ['length' => 6, 'expires_in' => 300, 'template' => 'login-code']`,
    `Map<String, Object> otp = sms.sendOtp("+971500000000");
// optional: SigmaMsg.otpOptions().length(6).expiresIn(300).maxAttempts(5).template("login-code")`,
  ),
)

const otpVerifySamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/otp/verify" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{ "to": "+971500000000", "code": "482913" }'`,
    `const result = await sms.verifyOtp('+971500000000', codeFromTheUser)
if (result.verified) {
  // log the user in
}`,
    `result = sms.verify_otp("+971500000000", code_from_the_user)
if result["verified"]:
    pass  # log the user in`,
    `$result = $sms->verifyOtp('+971500000000', $codeFromTheUser);
if ($result['verified']) {
    // log the user in
}`,
    `Map<String, Object> result = sms.verifyOtp("+971500000000", codeFromTheUser);
if (Boolean.TRUE.equals(result.get("verified"))) {
    // log the user in
}`,
  ),
)

const otpVerifyResponse = `{
  "status": "success",
  "message": "The code is correct",
  "data": {
    "id": "1a3a473f-dfaf-4bc0-b95b-0b68bb34d9aa",
    "verified": true,
    "status": "verified",
    "attempts_left": 4,
    "expires_at": "2026-01-01T10:05:00Z"
  }
}`

const templateSamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/messages/send" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "to": "+971500000000",
    "template": "order-shipped",
    "variables": { "name": "Asha", "order_id": "A-77" }
  }'`,
    `await sms.sendTemplate('+971500000000', 'order-shipped', { name: 'Asha', order_id: 'A-77' })`,
    `sms.send_template("+971500000000", "order-shipped", {"name": "Asha", "order_id": "A-77"})`,
    `$sms->sendTemplate('+971500000000', 'order-shipped', ['name' => 'Asha', 'order_id' => 'A-77']);`,
    `sms.sendTemplate("+971500000000", "order-shipped", Map.of("name", "Asha", "order_id", "A-77"));`,
  ),
)

const idempotencySamples = computed(() =>
  samples(
    `curl -X POST "${apiBase.value}/v1/messages/send" \\
  -H "x-api-key: $SIGMAMSG_API_KEY" \\
  -H "Idempotency-Key: order-A-77-shipped" \\
  -H "Content-Type: application/json" \\
  -d '{ "to": "+971500000000", "content": "Your order A-77 has shipped" }'`,
    `await sms.send('+971500000000', 'Your order A-77 has shipped', {
  idempotencyKey: 'order-A-77-shipped',
})`,
    `sms.send("+971500000000", "Your order A-77 has shipped", idempotency_key="order-A-77-shipped")`,
    `$sms->send('+971500000000', 'Your order A-77 has shipped', ['idempotency_key' => 'order-A-77-shipped']);`,
    `sms.send("+971500000000", "Your order A-77 has shipped",
    SigmaMsg.options().idempotencyKey("order-A-77-shipped"));`,
  ),
)

const limitResponse = `HTTP/1.1 429 Too Many Requests
Retry-After: 18

{
  "status": "error",
  "message": "The project can send 60 messages per minute. Try again in 18 seconds",
  "data": { "retry_after": 18 }
}`

const webhookPayload = `POST /your/webhook HTTP/1.1
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
X-Event-Type: message.phone.delivered
Content-Type: application/json

{
  "specversion": "1.0",
  "id": "8b0e5c1f-6f7a-4f39-9a59-2d0c3c1d7e21",
  "type": "message.phone.delivered",
  "time": "2026-01-01T10:00:04Z",
  "datacontenttype": "application/json",
  "data": {
    "id": "32343a19-da5e-4b1b-a767-3298a73703cb",
    "project_id": "6a1b0e47-8a59-4a6a-9a5c-0f1c3a3e2b10",
    "request_id": "order-A-77",
    "owner": "+971501110000",
    "contact": "+971500000000",
    "content": "Your order A-77 has shipped",
    "timestamp": "2026-01-01T10:00:04Z"
  }
}`

const errorResponse = `{
  "status": "error",
  "message": "validation errors while sending the message",
  "data": {
    "to": ["The to field must be a valid E.164 phone number"]
  }
}`

const sdks = computed(() => [
  {
    id: 'node',
    label: 'Node.js',
    requirement: 'Node.js 18 or newer, no dependencies',
    file: '/sdks/node/sigmamsg.mjs',
    install:
      'Download sigmamsg.mjs into your project. For TypeScript also save sigmamsg.d.mts next to it.',
    extraFiles: ['/sdks/node/sigmamsg.d.mts'],
    language: 'javascript',
    code: `import { SigmaMsg, RateLimitError } from './sigmamsg.mjs'

const sms = new SigmaMsg({
  apiKey: process.env.SIGMAMSG_API_KEY,
  baseUrl: '${apiBase.value}',
})

await sms.send('+971500000000', 'Hello from SigmaMsg')
await sms.sendTemplate('+971500000000', 'order-shipped', { name: 'Asha' })
const otp = await sms.sendOtp('+971500000000')
const { verified } = await sms.verifyOtp('+971500000000', '482913')

try {
  await sms.send('+971500000000', 'Hello')
} catch (error) {
  if (error instanceof RateLimitError) {
    console.log('try again in', error.retryAfter, 'seconds')
  }
}`,
  },
  {
    id: 'python',
    label: 'Python',
    requirement: 'Python 3.8 or newer, no dependencies',
    file: '/sdks/python/sigmamsg.py',
    install: 'Download sigmamsg.py next to your code.',
    language: 'python',
    code: `import os
from sigmamsg import SigmaMsg, RateLimitError

sms = SigmaMsg(api_key=os.environ["SIGMAMSG_API_KEY"], base_url="${apiBase.value}")

sms.send("+971500000000", "Hello from SigmaMsg")
sms.send_template("+971500000000", "order-shipped", {"name": "Asha"})
otp = sms.send_otp("+971500000000")
result = sms.verify_otp("+971500000000", "482913")

try:
    sms.send("+971500000000", "Hello")
except RateLimitError as error:
    print("try again in", error.retry_after, "seconds")`,
  },
  {
    id: 'php',
    label: 'PHP',
    requirement: 'PHP 8.1 or newer with the curl extension',
    file: '/sdks/php/sigmamsg.php',
    install:
      'Download sigmamsg.php and require it. No Composer packages are needed.',
    language: 'php',
    code: `<?php
require 'sigmamsg.php';

use SigmaMsg\\Client;
use SigmaMsg\\RateLimitException;

$sms = new Client(getenv('SIGMAMSG_API_KEY'), '${apiBase.value}');

$sms->send('+971500000000', 'Hello from SigmaMsg');
$sms->sendTemplate('+971500000000', 'order-shipped', ['name' => 'Asha']);
$otp = $sms->sendOtp('+971500000000');
$result = $sms->verifyOtp('+971500000000', '482913');

try {
    $sms->send('+971500000000', 'Hello');
} catch (RateLimitException $e) {
    echo 'try again in ' . $e->retryAfter . ' seconds';
}`,
  },
  {
    id: 'laravel',
    label: 'Laravel',
    requirement: 'Laravel 9 or newer',
    file: '/sdks/php/sigmamsg.php',
    install:
      'The same sigmamsg.php has the SigmaMsg facade. Save it as app/Support/sigmamsg.php, add it to autoload.classmap in composer.json, run composer dump-autoload, add SigmaMsg\\Laravel\\SigmaMsgServiceProvider::class to bootstrap/providers.php (config/app.php before Laravel 11) and set SIGMAMSG_API_KEY and SIGMAMSG_BASE_URL in .env.',
    language: 'php',
    code: `// .env
// SIGMAMSG_API_KEY=sk_...
// SIGMAMSG_BASE_URL=${apiBase.value}

use SigmaMsg\\Laravel\\Facades\\SigmaMsg;

SigmaMsg::send($user->phone, 'Your order has shipped');
SigmaMsg::sendTemplate($user->phone, 'order-shipped', ['name' => $user->name]);

$otp = SigmaMsg::sendOtp($request->phone);
$result = SigmaMsg::verifyOtp($request->phone, $request->code);`,
  },
  {
    id: 'java',
    label: 'Java',
    requirement: 'Java 11 or newer, no dependencies',
    file: '/sdks/java/SigmaMsg.java',
    install:
      'Copy SigmaMsg.java into src/main/java/com/cybersigmacs/sigmamsg in your project.',
    language: 'java',
    code: `import com.cybersigmacs.sigmamsg.SigmaMsg;
import java.util.Map;

SigmaMsg sms = new SigmaMsg(System.getenv("SIGMAMSG_API_KEY"), "${apiBase.value}");

sms.send("+971500000000", "Hello from SigmaMsg");
sms.sendTemplate("+971500000000", "order-shipped", Map.of("name", "Asha"));
Map<String, Object> otp = sms.sendOtp("+971500000000");
Map<String, Object> result = sms.verifyOtp("+971500000000", "482913");

try {
    sms.send("+971500000000", "Hello");
} catch (SigmaMsg.RateLimitException e) {
    System.out.println("try again in " + e.getRetryAfter() + " seconds");
}`,
  },
])

const selectedSdk = ref('node')
const currentSdk = computed(
  () =>
    sdks.value.find((sdk) => sdk.id === selectedSdk.value) ?? sdks.value[0]!,
)
</script>

<template>
  <div class="hs-page docs-page">
    <SitePageHero
      crumb="API docs"
      eyebrow="Developer docs"
      lead="Create a project, copy its API key and send your first SMS. SigmaMsg picks one of your phones, moves a message to another phone when one fails and tells your app what happened."
      :links="heroLinks"
      :icon="mdiBookOpenVariant"
    >
      Send SMS from any app with
      <span class="hs-gradient-text">one API key.</span>
    </SitePageHero>

    <div class="hs-container docs-layout">
      <nav class="docs-nav" aria-label="Documentation">
        <p class="docs-nav-label hs-mono">On this page</p>
        <ul>
          <li v-for="section in sections" :key="section.id">
            <a
              :href="`#${section.id}`"
              :class="{ 'is-active': activeSection === section.id }"
              :aria-current="activeSection === section.id ? 'true' : undefined"
              >{{ section.label }}</a
            >
          </li>
        </ul>
      </nav>

      <div class="docs-content">
        <section id="quick-start" aria-labelledby="quick-start-title">
          <h2 id="quick-start-title">Quick start</h2>
          <ol class="docs-steps">
            <li>
              <span class="docs-step-icon"
                ><LandingIcon :path="mdiCellphoneLink"
              /></span>
              <div>
                <h3>Connect your phones</h3>
                <p>
                  Install the SigmaMsg app on one or more Android phones and
                  sign in with a
                  <NuxtLink to="/phone-api-keys">phone API key</NuxtLink>. Every
                  phone with a SIM card can now send SMS.
                </p>
              </div>
            </li>
            <li>
              <span class="docs-step-icon"
                ><LandingIcon :path="mdiKeyVariant"
              /></span>
              <div>
                <h3>Create a project</h3>
                <p>
                  Open <NuxtLink to="/projects">Projects</NuxtLink> and create
                  one for each app, for example <em>Online store</em> or
                  <em>Login page</em>. Copy its API key. It starts with
                  <code>sk_</code> and is shown only once.
                </p>
              </div>
            </li>
            <li>
              <span class="docs-step-icon"
                ><LandingIcon :path="mdiSend"
              /></span>
              <div>
                <h3>Send an SMS</h3>
                <p>
                  Send <code>to</code> and <code>content</code>. You don't pick
                  a phone: SigmaMsg does.
                </p>
              </div>
            </li>
          </ol>
          <DocsCode :samples="sendSamples" />
          <p>
            The message is queued with the status <code>pending</code>. Keep its
            <code>id</code> to check the status later, or let a
            <a href="#webhooks">webhook</a> tell your app.
          </p>
        </section>

        <section id="authentication" aria-labelledby="authentication-title">
          <h2 id="authentication-title">API keys</h2>
          <p>
            Send the key in the <code>x-api-key</code> header of every request
            to <code>{{ apiBase }}</code>. Keep it on your server: never put it
            in a website, a mobile app or a public repository.
          </p>
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Key</th>
                  <th>Use it for</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><code>sk_…</code> project key</td>
                  <td>
                    Your apps. One key per app, which you can limit, disable or
                    replace without touching your other apps.
                  </td>
                </tr>
                <tr>
                  <td>Account key</td>
                  <td>
                    Scripts you run yourself. It can do everything on your
                    account, so don't give it to other apps.
                  </td>
                </tr>
                <tr>
                  <td><code>pk_…</code> phone key</td>
                  <td>Only the SigmaMsg app on your phones.</td>
                </tr>
              </tbody>
            </table>
          </div>
          <h3>What a project key can do</h3>
          <ul class="docs-list">
            <li>
              <strong>Send only</strong> (recommended): send messages and OTP
              codes, verify codes, list templates, and read the status and the
              report of its own messages. Every other endpoint returns
              <code>403</code>.
            </li>
            <li>
              <strong>Full access</strong>: the whole API except your account,
              billing and projects.
            </li>
            <li>
              <strong>Allowed IP addresses</strong>: add the IPs or ranges
              (<code>10.0.0.0/24</code>) of your servers and the key is refused
              from anywhere else.
            </li>
            <li>
              <strong>Phones</strong>: pick the phones a project sends from. A
              project with no phones uses every phone on your account.
            </li>
            <li>
              Disable a key or create a new one on the
              <NuxtLink to="/projects">Projects</NuxtLink> page. The page also
              shows when and from which IP address each key was last used.
            </li>
          </ul>
        </section>

        <section id="send" aria-labelledby="send-title">
          <h2 id="send-title">Send SMS</h2>
          <p class="docs-endpoint">
            <span class="docs-method is-post hs-mono">POST</span>
            <code>/v1/messages/send</code>
          </p>
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Field</th>
                  <th>Description</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>
                    <code>to</code> <span class="docs-required">required</span>
                  </td>
                  <td>
                    The phone number in international format, for example
                    <code>+971500000000</code>.
                  </td>
                </tr>
                <tr>
                  <td><code>content</code></td>
                  <td>
                    The text, up to 2048 characters. Required unless you send a
                    <code>template</code>.
                  </td>
                </tr>
                <tr>
                  <td><code>template</code>, <code>variables</code></td>
                  <td>
                    The name of a <a href="#templates">template</a> and the
                    values of its variables.
                  </td>
                </tr>
                <tr>
                  <td><code>from</code></td>
                  <td>
                    Optional. The number of the phone which must send it. Leave
                    it out and SigmaMsg picks a phone.
                  </td>
                </tr>
                <tr>
                  <td><code>send_at</code></td>
                  <td>
                    Optional. Send it later, for example
                    <code>2026-01-01T09:00:00+04:00</code>.
                  </td>
                </tr>
                <tr>
                  <td><code>request_id</code></td>
                  <td>
                    Optional. Your own ID, for example the order number. It is
                    returned in every webhook event of the message.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <DocsCode
            title="Response · 200"
            :samples="[
              {
                id: 'json',
                label: 'JSON',
                language: 'json',
                code: sendResponse,
              },
            ]"
          />

          <h3>Send the same text to many numbers</h3>
          <p class="docs-endpoint">
            <span class="docs-method is-post hs-mono">POST</span>
            <code>/v1/messages/bulk-send</code>
            <span class="docs-note">up to 1,000 numbers</span>
          </p>
          <DocsCode :samples="bulkSamples" />

          <h3>Check the status</h3>
          <p class="docs-endpoint">
            <span class="docs-method is-get hs-mono">GET</span>
            <code>/v1/messages/{id}</code>
          </p>
          <DocsCode :samples="statusSamples" />
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Status</th>
                  <th>Meaning</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><code>pending</code>, <code>scheduled</code></td>
                  <td>Waiting for its phone.</td>
                </tr>
                <tr>
                  <td><code>sending</code></td>
                  <td>The phone picked it up.</td>
                </tr>
                <tr>
                  <td><code>sent</code></td>
                  <td>
                    The phone sent it. The delivery report has not arrived.
                  </td>
                </tr>
                <tr>
                  <td><code>delivered</code></td>
                  <td>The network confirmed the delivery.</td>
                </tr>
                <tr>
                  <td><code>failed</code>, <code>expired</code></td>
                  <td>
                    No phone could send it. <code>failure_reason</code> says
                    why.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section id="routing" aria-labelledby="routing-title">
          <h2 id="routing-title">Phones and failover</h2>
          <p>When you leave out <code>from</code>, SigmaMsg picks the phone:</p>
          <ul class="docs-list">
            <li>
              Only <strong>online</strong> phones are picked: phones which sent
              a heartbeat in the last 35 minutes. When every phone is offline,
              the message waits on the phone which was seen last.
            </li>
            <li>
              The <strong>least busy</strong> phone gets the message, so a bulk
              send is spread over all your phones.
            </li>
            <li>
              A phone which reached the <strong>daily SMS limit</strong> of its
              SIM plan is skipped. Set the limit on the
              <NuxtLink to="/settings#phones">settings page</NuxtLink>.
            </li>
            <li>
              When a phone reports that it could not send the message, or does
              not pick it up before it expires, the message
              <strong>moves to another phone</strong>. A message which a phone
              may have sent is never moved, so nobody gets it twice.
            </li>
          </ul>
          <p>
            The <code>owner</code> of the message is the phone which sends it
            and <code>auto_routed</code> is <code>true</code>.
          </p>
        </section>

        <section id="otp" aria-labelledby="otp-title">
          <h2 id="otp-title">OTP codes</h2>
          <p>
            SigmaMsg creates the code, sends it and checks it, so you don't
            store codes yourself.
          </p>
          <p class="docs-endpoint">
            <span class="docs-method is-post hs-mono">POST</span>
            <code>/v1/otp/send</code>
          </p>
          <DocsCode :samples="otpSendSamples" />
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Field</th>
                  <th>Default</th>
                  <th>Description</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>
                    <code>to</code> <span class="docs-required">required</span>
                  </td>
                  <td>-</td>
                  <td>The phone number which gets the code.</td>
                </tr>
                <tr>
                  <td><code>length</code></td>
                  <td>6</td>
                  <td>4 to 10 digits.</td>
                </tr>
                <tr>
                  <td><code>expires_in</code></td>
                  <td>300</td>
                  <td>Seconds until the code expires, 30 to 3600.</td>
                </tr>
                <tr>
                  <td><code>max_attempts</code></td>
                  <td>5</td>
                  <td>
                    Wrong codes allowed before the code is blocked, 1 to 10.
                  </td>
                </tr>
                <tr>
                  <td><code>content</code> or <code>template</code></td>
                  <td>A standard text</td>
                  <td v-pre>
                    Your own text. It must contain {{ code }} and can use
                    {{ minutes }}, {{ seconds }} and your own
                    <code>variables</code>.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p>
            The response has the <code>id</code> of the code and when it
            expires. It never contains the code itself.
          </p>

          <p class="docs-endpoint">
            <span class="docs-method is-post hs-mono">POST</span>
            <code>/v1/otp/verify</code>
          </p>
          <DocsCode :samples="otpVerifySamples" />
          <DocsCode
            title="Response · 200"
            :samples="[
              {
                id: 'json',
                label: 'JSON',
                language: 'json',
                code: otpVerifyResponse,
              },
            ]"
          />
          <ul class="docs-list">
            <li>
              <code>verified</code> is <code>true</code> only once. A used,
              expired or blocked code returns <code>false</code> with its
              <code>status</code>.
            </li>
            <li>
              After <code>max_attempts</code> wrong codes the code is blocked.
              <code>attempts_left</code> tells you how many tries are left.
            </li>
            <li>
              A new code for the same number can be sent after 60 seconds, and
              at most 5 times an hour. Otherwise the API returns
              <code>429</code> with <code>Retry-After</code>.
            </li>
            <li>A code can only be verified by the project which sent it.</li>
          </ul>
        </section>

        <section id="templates" aria-labelledby="templates-title">
          <h2 id="templates-title">Templates</h2>
          <p>
            Keep the text of your messages on the
            <NuxtLink to="/message-templates">Message Templates</NuxtLink> page
            instead of in your code, for example <strong>order-shipped</strong>:
            <code v-pre
              >Hi {{ name }}, your order {{ order_id }} has shipped.</code
            >
            Then send the template name and the values.
          </p>
          <DocsCode :samples="templateSamples" />
          <p>
            A variable without a value returns <code>422</code> and nothing is
            sent. Templates work for bulk messages and OTP codes too.
          </p>
        </section>

        <section id="idempotency" aria-labelledby="idempotency-title">
          <h2 id="idempotency-title">Safe retries</h2>
          <p>
            A request can time out after SigmaMsg queued the message. Send an
            <code>Idempotency-Key</code> header and retry with the same key: the
            message is queued once and the retry gets the first response back.
          </p>
          <DocsCode :samples="idempotencySamples" />
          <ul class="docs-list">
            <li>
              Works on <code>/v1/messages/send</code>,
              <code>/v1/messages/bulk-send</code> and <code>/v1/otp/send</code>.
              Keys are kept for 24 hours, per project.
            </li>
            <li>
              A replayed response has the header
              <code>Idempotent-Replayed: true</code>.
            </li>
            <li>
              The same key with a different body returns <code>422</code>. A
              retry while the first request is still running returns
              <code>409</code>.
            </li>
            <li>A request which failed can be retried with the same key.</li>
            <li>The SDKs add a key to every send for you.</li>
          </ul>
        </section>

        <section id="limits" aria-labelledby="limits-title">
          <h2 id="limits-title">Limits</h2>
          <ul class="docs-list">
            <li>
              <strong>Per project</strong>: set messages per minute and per day
              on the <NuxtLink to="/projects">Projects</NuxtLink> page. A
              request over the limit is refused and nothing is sent.
            </li>
            <li>
              <strong>Per phone</strong>: messages per minute protect the phone
              from being blocked by Android. The daily SMS limit keeps you
              inside your SIM plan, and you get an email and a
              <code>phone.daily_limit.warning</code> webhook event when a phone
              gets close to it.
            </li>
            <li>
              <strong>OTP codes</strong>: 60 seconds between codes and 5 codes
              an hour for each number.
            </li>
          </ul>
          <DocsCode
            title="Over the limit"
            :samples="[
              {
                id: 'http',
                label: 'HTTP',
                language: 'json',
                code: limitResponse,
              },
            ]"
          />
        </section>

        <section id="webhooks" aria-labelledby="webhooks-title">
          <h2 id="webhooks-title">Webhooks</h2>
          <p>
            Add a webhook on the
            <NuxtLink to="/settings#webhook-settings">settings page</NuxtLink>
            and pick a project: the webhook then gets events only for the
            messages which that project sent. Without a project it gets the
            events of the phones you select.
          </p>
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Event</th>
                  <th>When</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><code>message.phone.sent</code></td>
                  <td>A phone sent the message.</td>
                </tr>
                <tr>
                  <td><code>message.phone.delivered</code></td>
                  <td>The network confirmed the delivery.</td>
                </tr>
                <tr>
                  <td><code>message.send.failed</code></td>
                  <td>No phone could send the message.</td>
                </tr>
                <tr>
                  <td><code>message.send.expired</code></td>
                  <td>The message expired before it was sent.</td>
                </tr>
                <tr>
                  <td><code>message.phone.received</code></td>
                  <td>A phone received an SMS.</td>
                </tr>
                <tr>
                  <td><code>phone.daily_limit.warning</code></td>
                  <td>A phone is close to, or reached, its daily SMS limit.</td>
                </tr>
                <tr>
                  <td>
                    <code>phone.heartbeat.offline</code>, <code>.online</code>
                  </td>
                  <td>A phone stopped or started sending heartbeats.</td>
                </tr>
              </tbody>
            </table>
          </div>
          <DocsCode
            title="Request to your server"
            :samples="[
              {
                id: 'http',
                label: 'HTTP',
                language: 'json',
                code: webhookPayload,
              },
            ]"
          />
          <p>
            The <code>Authorization</code> header has a JWT signed (HS256) with
            the signing key of the webhook. Check it before you trust the event.
            Answer with a <code>2xx</code> status.
          </p>
        </section>

        <section id="errors" aria-labelledby="errors-title">
          <h2 id="errors-title">Errors</h2>
          <div class="docs-table-wrap">
            <table class="docs-table">
              <thead>
                <tr>
                  <th>Status</th>
                  <th>Meaning</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><span class="docs-status hs-mono">400</span></td>
                  <td>The body is not valid JSON.</td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">401</span></td>
                  <td>The API key is missing or wrong.</td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">403</span></td>
                  <td>
                    The key is disabled, used from an IP which is not allowed,
                    or has the send only scope. Or <code>from</code> is not one
                    of the project's phones.
                  </td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">404</span></td>
                  <td>The message, template or code does not exist.</td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">409</span></td>
                  <td>
                    A request with the same Idempotency-Key is still running.
                  </td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">422</span></td>
                  <td>
                    A field is wrong. <code>data</code> lists the problem of
                    each field.
                  </td>
                </tr>
                <tr>
                  <td><span class="docs-status hs-mono">429</span></td>
                  <td>
                    A limit was reached. Wait <code>Retry-After</code> seconds.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <DocsCode
            title="Response · 422"
            :samples="[
              {
                id: 'json',
                label: 'JSON',
                language: 'json',
                code: errorResponse,
              },
            ]"
          />
        </section>

        <section id="sdks" aria-labelledby="sdks-title">
          <h2 id="sdks-title">SDKs</h2>
          <p>
            Each SDK is one file without dependencies. They add an
            <code>Idempotency-Key</code> to every send, retry network errors
            safely and raise a typed error for <code>401</code>,
            <code>403</code>, <code>404</code>, <code>422</code> and
            <code>429</code>.
          </p>
          <div class="docs-sdk-tabs" role="tablist" aria-label="SDK">
            <button
              v-for="sdk in sdks"
              :key="sdk.id"
              type="button"
              role="tab"
              class="docs-sdk-tab"
              :class="{ 'is-active': sdk.id === currentSdk.id }"
              :aria-selected="sdk.id === currentSdk.id"
              @click="selectedSdk = sdk.id"
            >
              {{ sdk.label }}
            </button>
          </div>
          <div class="docs-sdk" role="tabpanel">
            <div class="docs-sdk-head">
              <div>
                <p class="docs-sdk-requirement">{{ currentSdk.requirement }}</p>
                <p class="docs-sdk-install">{{ currentSdk.install }}</p>
              </div>
              <div class="docs-sdk-files">
                <a
                  v-for="file in [
                    currentSdk.file,
                    ...(currentSdk.extraFiles ?? []),
                  ]"
                  :key="file"
                  class="hs-btn hs-btn-ghost hs-btn-sm"
                  :href="file"
                  download
                >
                  <LandingIcon :path="mdiDownload" />
                  {{ file.split('/').pop() }}
                </a>
              </div>
            </div>
            <DocsCode
              :key="currentSdk.id"
              :samples="[
                {
                  id: currentSdk.id,
                  label: currentSdk.label,
                  language: currentSdk.language,
                  code: currentSdk.code,
                },
              ]"
            />
          </div>
        </section>

        <section id="reference" aria-labelledby="reference-title">
          <h2 id="reference-title">API reference</h2>
          <p>
            Every endpoint of the API. The same description is available as
            OpenAPI at
            <a
              :href="`${apiBase}/v1/docs/openapi.json`"
              target="_blank"
              rel="noopener"
              ><code>/v1/docs/openapi.json</code></a
            >
            for Postman and code generators.
          </p>
          <DocsReference :api-base="apiBase" />
        </section>

        <div class="docs-next">
          <NuxtLink to="/projects" class="hs-btn hs-btn-primary">
            Create a project <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
          <NuxtLink to="/developers" class="hs-link">
            More code examples <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<style lang="scss">
.v-application.hs-site .docs-page {
  .docs-table-wrap {
    margin: 16px 0 24px;
    overflow-x: auto;
    border: 1px solid var(--hs-line);
    border-radius: var(--hs-radius);
  }

  .docs-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 14px;

    th,
    td {
      padding: 10px 14px;
      border-bottom: 1px solid var(--hs-line);
      text-align: left;
      vertical-align: top;
    }

    th {
      color: var(--hs-dim);
      font-size: 12px;
      font-weight: 600;
      letter-spacing: 0.04em;
      text-transform: uppercase;
      background: rgb(255 255 255 / 2%);
    }

    td {
      color: var(--hs-muted);
    }

    td:first-child {
      color: var(--hs-text);
      white-space: nowrap;
    }

    tr:last-child td {
      border-bottom: 0;
    }
  }

  .docs-type {
    color: var(--hs-dim);
    font-size: 12px;
    white-space: nowrap;
  }

  .docs-required {
    margin-left: 6px;
    color: var(--hs-amber);
    font-size: 11px;
    font-weight: 600;
  }

  .docs-example {
    display: block;
    margin-top: 2px;
    color: var(--hs-dim);
    font-size: 12px;
  }

  .docs-status {
    color: var(--hs-amber);
    font-weight: 700;
  }

  code {
    padding: 1px 6px;
    border-radius: 6px;
    background: rgb(154 170 192 / 12%);
    color: var(--hs-text);
    font-size: 0.88em;
  }

  pre code {
    padding: 0;
    background: transparent;
  }
}
</style>

<style scoped lang="scss">
.docs-layout {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  gap: 56px;
  padding-top: 24px;
  padding-bottom: 96px;
}

.docs-nav {
  position: sticky;
  top: calc(var(--hs-nav-h) + 24px);
  align-self: start;
  max-height: calc(100vh - var(--hs-nav-h) - 48px);
  overflow-y: auto;

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    border-left: 1px solid var(--hs-line);
  }

  a {
    display: block;
    margin-left: -1px;
    padding: 6px 0 6px 16px;
    border-left: 2px solid transparent;
    color: var(--hs-muted);
    font-size: 14px;
    text-decoration: none;
    transition:
      color 0.15s ease,
      border-color 0.15s ease;

    &:hover {
      color: var(--hs-text);
    }

    &.is-active {
      border-left-color: var(--hs-cyan);
      color: var(--hs-text);
    }
  }
}

.docs-nav-label {
  margin: 0 0 10px;
  color: var(--hs-dim);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.docs-content {
  max-width: 820px;
  color: var(--hs-muted);
  font-size: 16px;
  line-height: 1.7;

  > section {
    padding-top: 24px;
    padding-bottom: 32px;
    border-bottom: 1px solid var(--hs-line);
    scroll-margin-top: calc(var(--hs-nav-h) + 16px);
  }

  h2 {
    margin: 0 0 16px;
    color: var(--hs-text);
    font-family: var(--hs-font-display);
    font-size: clamp(26px, 3vw, 32px);
    font-weight: 600;
    letter-spacing: -0.01em;
  }

  h3 {
    margin: 28px 0 8px;
    color: var(--hs-text);
    font-size: 18px;
    font-weight: 600;
  }

  p {
    margin: 0 0 12px;
  }

  a {
    color: var(--hs-cyan);
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }

  strong {
    color: var(--hs-text);
  }
}

.docs-steps {
  display: grid;
  gap: 16px;
  margin: 0 0 8px;
  padding: 0;
  list-style: none;

  li {
    display: flex;
    gap: 16px;
    padding: 18px;
    border: 1px solid var(--hs-line);
    border-radius: var(--hs-radius);
    background: var(--hs-card);
  }

  h3 {
    margin: 0 0 4px;
    font-size: 16px;
  }

  p {
    margin: 0;
    font-size: 15px;
  }
}

.docs-step-icon {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: rgb(0 212 255 / 12%);
  color: var(--hs-cyan);

  svg {
    width: 20px;
    height: 20px;
  }
}

.docs-list {
  margin: 8px 0 16px;
  padding-left: 20px;

  li {
    margin-bottom: 8px;
  }
}

.docs-endpoint {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 20px !important;
}

.docs-method {
  padding: 3px 8px;
  border-radius: 6px;
  color: #0b1220;
  font-size: 11px;
  font-weight: 700;

  &.is-post {
    background: var(--hs-green);
  }

  &.is-get {
    background: #6aabf1;
  }
}

.docs-note {
  color: var(--hs-dim);
  font-size: 13px;
}

.docs-sdk-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 20px 0 0;
}

.docs-sdk-tab {
  padding: 8px 14px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 999px;
  background: transparent;
  font-family: inherit;
  color: var(--hs-muted);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;

  &:hover {
    color: var(--hs-text);
  }

  &.is-active {
    border-color: var(--hs-cyan);
    color: var(--hs-text);
    background: rgb(0 212 255 / 10%);
  }

  &:focus-visible {
    outline: 2px solid var(--hs-cyan);
    outline-offset: 2px;
  }
}

.docs-sdk {
  margin-top: 16px;
}

.docs-sdk-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;

  p {
    margin: 0;
  }
}

.docs-sdk-files {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.docs-sdk-requirement {
  color: var(--hs-text);
  font-weight: 600;
}

.docs-sdk-install {
  font-size: 14px;
}

.docs-next {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 20px;
  margin-top: 40px;
}

@media (max-width: 959px) {
  .docs-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
  }

  .docs-nav {
    display: none;
  }
}
</style>
