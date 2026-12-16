<script setup lang="ts">
import {
  mdiArrowRight,
  mdiCheckCircleOutline,
  mdiWebhook,
  mdiShieldKeyOutline,
  mdiEmailAlertOutline,
  mdiRepeat,
} from '@mdi/js'

// The eight event types the API can deliver to a webhook.
const eventTypes = [
  {
    type: 'message.phone.received',
    text: 'A text arrived on your phone',
    tone: 'violet',
  },
  {
    type: 'message.phone.sent',
    text: 'Your phone handed a message to the carrier',
    tone: 'cyan',
  },
  {
    type: 'message.phone.delivered',
    text: 'The carrier confirmed delivery',
    tone: 'green',
  },
  {
    type: 'message.send.failed',
    text: 'A message could not be sent',
    tone: 'red',
  },
  {
    type: 'message.send.expired',
    text: 'A message expired before it was sent',
    tone: 'amber',
  },
  {
    type: 'message.call.missed',
    text: 'Your phone missed a call',
    tone: 'violet',
  },
  {
    type: 'phone.heartbeat.offline',
    text: 'Your phone stopped checking in',
    tone: 'red',
  },
  {
    type: 'phone.heartbeat.online',
    text: 'Your phone is back online',
    tone: 'green',
  },
]

interface StreamItem {
  key: number
  type: string
  text: string
  tone: string
}

const stream = ref<StreamItem[]>([])
const root = ref<HTMLElement | null>(null)
let counter = 0
let timer: ReturnType<typeof setInterval> | undefined
let observer: IntersectionObserver | null = null

function push() {
  const event = eventTypes[counter % eventTypes.length]!
  stream.value = [{ key: counter, ...event }, ...stream.value].slice(0, 5)
  counter++
}

function start() {
  if (timer) return
  timer = setInterval(push, 2200)
}

function stop() {
  clearInterval(timer)
  timer = undefined
}

for (let index = 0; index < 4; index++) push()

onMounted(() => {
  const reducedMotion = window.matchMedia(
    '(prefers-reduced-motion: reduce)',
  ).matches
  if (reducedMotion || !root.value || !('IntersectionObserver' in window)) {
    return
  }
  observer = new IntersectionObserver(([entry]) =>
    entry?.isIntersecting ? start() : stop(),
  )
  observer.observe(root.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  stop()
})
</script>

<template>
  <section
    id="webhooks"
    ref="root"
    class="hs-section hs-webhooks"
    aria-labelledby="webhooks-title"
  >
    <div class="hs-container hs-webhooks-layout">
      <div v-reveal class="hs-webhooks-visual" aria-hidden="true">
        <div class="hs-webhooks-stream hs-glass">
          <div class="hs-webhooks-stream-head">
            <span><LandingIcon :path="mdiWebhook" /> Event stream</span>
            <span class="hs-mono">POST → your-app.example/hooks</span>
          </div>
          <TransitionGroup tag="ul" name="hs-stream" class="hs-webhooks-list">
            <li v-for="item in stream" :key="item.key">
              <i :class="`is-${item.tone}`" />
              <span class="hs-mono hs-webhooks-type">{{ item.type }}</span>
              <span class="hs-webhooks-text">{{ item.text }}</span>
              <span class="hs-webhooks-status hs-mono">200</span>
            </li>
          </TransitionGroup>
        </div>

        <div class="hs-webhooks-request hs-glass">
          <p class="hs-webhooks-label hs-mono">Example request</p>
          <pre><code><b>POST</b> /hooks HTTP/1.1
<em>Content-Type:</em> application/json
<em>X-Event-Type:</em> message.phone.received
<em>Authorization:</em> Bearer eyJhbGciOi…

{
  "specversion": "1.0",
  "type": "message.phone.received",
  "source": "/v1/messages/receive",
  "data": {
    "owner": "+18005550199",
    "contact": "+18005550100",
    "content": "Is my order ready?"
  }
}</code></pre>
        </div>
      </div>

      <div class="hs-webhooks-copy">
        <LandingSectionHeading
          eyebrow="C · Advanced webhooks"
          heading-id="webhooks-title"
          lead="Forward incoming SMS events and supported messaging callbacks to your own application endpoints. Every event is a standard CloudEvents JSON payload sent with a POST request."
        >
          Make Your Applications
          <span class="hs-gradient-text">Respond in Real Time.</span>
        </LandingSectionHeading>

        <ul v-reveal="80" class="hs-webhooks-points">
          <li>
            <LandingIcon :path="mdiCheckCircleOutline" />
            <span>
              <strong>Callback URLs per event.</strong>
              Subscribe any HTTPS endpoint to the events and phones you care
              about. Eight event types cover messages, missed calls and phone
              status.
            </span>
          </li>
          <li>
            <LandingIcon :path="mdiShieldKeyOutline" />
            <span>
              <strong>Verifiable requests.</strong>
              Add a signing key and each request carries a JWT in the
              <code>Authorization</code> header, plus an
              <code>X-Event-Type</code> header for easy routing.
            </span>
          </li>
          <li>
            <LandingIcon :path="mdiRepeat" />
            <span>
              <strong>Error handling built in.</strong>
              Each delivery gets a 5-second timeout and one automatic retry.
            </span>
          </li>
          <li>
            <LandingIcon :path="mdiEmailAlertOutline" />
            <span>
              <strong>Failure alerts.</strong>
              If your endpoint still fails, an email names the event and the
              status code it returned. You can switch these alerts on or off in
              Settings.
            </span>
          </li>
        </ul>

        <div v-reveal="140" class="hs-webhooks-links">
          <a
            href="https://docs.httpsms.com/webhooks/introduction"
            class="hs-btn hs-btn-ghost hs-btn-sm"
            target="_blank"
            rel="noopener"
          >
            <LandingIcon :path="mdiWebhook" /> Webhook documentation
          </a>
          <NuxtLink
            to="/blog/forward-incoming-sms-from-phone-to-webhook"
            class="hs-link"
          >
            Integration example <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-webhooks-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  gap: clamp(40px, 6vw, 96px);
  align-items: center;
}

.hs-webhooks-visual {
  position: relative;
  display: grid;
  gap: 18px;
}

.hs-webhooks-stream {
  overflow: hidden;
  border-radius: var(--hs-radius-lg);
}

.hs-webhooks-stream-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  border-bottom: 1px solid var(--hs-line);
  font-size: 13.5px;
  font-weight: 600;

  span:first-child {
    display: inline-flex;
    gap: 8px;
    align-items: center;
  }

  svg {
    width: 18px;
    height: 18px;
    color: var(--hs-cyan);
  }

  .hs-mono {
    color: var(--hs-dim);
    font-size: 11.5px;
    font-weight: 400;
  }
}

.hs-webhooks-list {
  position: relative;
  height: 290px;
  margin: 0;
  padding: 8px 0;
  overflow: hidden;
  list-style: none;
  mask-image: linear-gradient(180deg, #000 70%, transparent);

  li {
    display: grid;
    grid-template-columns: 10px minmax(0, auto) minmax(0, 1fr) auto;
    gap: 14px;
    align-items: center;
    width: 100%;
    padding: 13px 18px;
    border-bottom: 1px solid rgb(154 170 192 / 7%);
  }

  li:first-child {
    background: linear-gradient(90deg, rgb(0 212 255 / 9%), transparent 70%);
  }

  i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
}

.hs-webhooks-type {
  color: var(--hs-text);
  font-size: 12.5px;
  white-space: nowrap;
}

.hs-webhooks-text {
  overflow: hidden;
  color: var(--hs-muted);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hs-webhooks-status {
  padding: 2px 8px;
  border-radius: 6px;
  background: rgb(46 230 166 / 12%);
  color: var(--hs-green);
  font-size: 11px;
}

.is-violet {
  background: var(--hs-violet);
  box-shadow: 0 0 10px var(--hs-violet);
}

.is-cyan {
  background: var(--hs-cyan);
  box-shadow: 0 0 10px var(--hs-cyan);
}

.is-green {
  background: var(--hs-green);
  box-shadow: 0 0 10px var(--hs-green);
}

.is-red {
  background: var(--hs-red);
  box-shadow: 0 0 10px var(--hs-red);
}

.is-amber {
  background: var(--hs-amber);
  box-shadow: 0 0 10px var(--hs-amber);
}

.hs-stream-enter-active {
  transition:
    opacity 0.6s var(--hs-ease),
    transform 0.6s var(--hs-ease);
}

.hs-stream-move {
  transition: transform 0.6s var(--hs-ease);
}

.hs-stream-leave-active {
  position: absolute;
  transition: opacity 0.3s ease;
}

.hs-stream-enter-from {
  opacity: 0;
  transform: translateY(-24px);
}

.hs-stream-leave-to {
  opacity: 0;
}

.hs-webhooks-request {
  width: min(460px, 92%);
  margin: -70px 0 0 auto;
  padding: 18px 20px;
  border-radius: var(--hs-radius);
  box-shadow: 0 40px 90px -30px rgb(0 0 0 / 95%);
  transform: rotate(-1.5deg);

  pre {
    margin: 0;
    overflow-x: auto;
    color: #c9d4e5;
    font-family: var(--hs-font-mono);
    font-size: 11.5px;
    line-height: 1.65;
  }

  b {
    color: var(--hs-green);
    font-weight: 600;
  }

  em {
    color: #7fc8ff;
    font-style: normal;
  }
}

.hs-webhooks-label {
  margin: 0 0 10px;
  color: var(--hs-dim);
  font-size: 10.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-webhooks-points {
  display: grid;
  gap: 18px;
  margin: 32px 0 0;
  padding: 0;
  list-style: none;

  li {
    display: flex;
    gap: 14px;
    color: var(--hs-muted);
    line-height: 1.6;
  }

  strong {
    display: block;
    color: var(--hs-text);
    font-weight: 600;
  }

  svg {
    flex: none;
    width: 22px;
    height: 22px;
    margin-top: 2px;
    color: var(--hs-cyan);
  }

  code {
    padding: 1px 6px;
    border-radius: 5px;
    background: rgb(0 212 255 / 9%);
    color: #bfefff;
    font-family: var(--hs-font-mono);
    font-size: 0.86em;
  }
}

.hs-webhooks-links {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 20px;
  align-items: center;
  margin-top: 32px;
}

@media (width <= 1145px) {
  .hs-webhooks-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-webhooks-visual {
    order: 2;
  }
}

@media (width <= 600px) {
  .hs-webhooks-list li {
    grid-template-columns: 10px minmax(0, 1fr) auto;
  }

  .hs-webhooks-text {
    display: none;
  }

  .hs-webhooks-request {
    width: 100%;
    margin-top: -40px;
    transform: none;
  }
}
</style>
