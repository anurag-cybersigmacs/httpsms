<script setup lang="ts">
import {
  mdiArrowRight,
  mdiKeyVariant,
  mdiSend,
  mdiInboxArrowDown,
  mdiProgressCheck,
  mdiPackageVariantClosed,
  mdiImageOutline,
} from '@mdi/js'

const appStore = useAppStore()
const config = useRuntimeConfig()

interface Endpoint {
  method: 'GET' | 'POST' | 'PUT' | 'DELETE'
  path: string
  summary: string
}

const groups: { id: string; label: string; endpoints: Endpoint[] }[] = [
  {
    id: 'messages',
    label: 'Messages',
    endpoints: [
      {
        method: 'POST',
        path: '/v1/messages/send',
        summary: 'Send an SMS, or an MMS with attachments',
      },
      {
        method: 'POST',
        path: '/v1/messages/bulk-send',
        summary: 'Send one message to many recipients',
      },
      {
        method: 'GET',
        path: '/v1/messages',
        summary: 'List messages between your phone and a contact',
      },
      {
        method: 'GET',
        path: '/v1/messages/search',
        summary: 'Search across your messages',
      },
      {
        method: 'GET',
        path: '/v1/messages/{messageID}',
        summary: 'Fetch one message and its current status',
      },
      {
        method: 'DELETE',
        path: '/v1/messages/{messageID}',
        summary: 'Delete a message',
      },
    ],
  },
  {
    id: 'bulk',
    label: 'Bulk',
    endpoints: [
      {
        method: 'POST',
        path: '/v1/bulk-messages',
        summary: 'Upload a CSV or Excel file of messages',
      },
      {
        method: 'GET',
        path: '/v1/bulk-messages',
        summary: 'List recent bulk uploads',
      },
    ],
  },
  {
    id: 'threads',
    label: 'Threads',
    endpoints: [
      {
        method: 'GET',
        path: '/v1/message-threads',
        summary: 'List conversations for a phone',
      },
      {
        method: 'PUT',
        path: '/v1/message-threads/{messageThreadID}',
        summary: 'Archive or update a conversation',
      },
      {
        method: 'DELETE',
        path: '/v1/message-threads/{messageThreadID}',
        summary: 'Delete a conversation',
      },
    ],
  },
  {
    id: 'webhooks',
    label: 'Webhooks',
    endpoints: [
      {
        method: 'GET',
        path: '/v1/webhooks',
        summary: 'List your webhook endpoints',
      },
      {
        method: 'POST',
        path: '/v1/webhooks',
        summary: 'Subscribe a URL to events',
      },
      {
        method: 'PUT',
        path: '/v1/webhooks/{webhookID}',
        summary: 'Change a webhook URL, events or phones',
      },
      {
        method: 'DELETE',
        path: '/v1/webhooks/{webhookID}',
        summary: 'Remove a webhook',
      },
    ],
  },
  {
    id: 'phones',
    label: 'Phones',
    endpoints: [
      { method: 'GET', path: '/v1/phones', summary: 'List your phones' },
      {
        method: 'PUT',
        path: '/v1/phones',
        summary: 'Update send rate, SIM, retries and expiry',
      },
      {
        method: 'GET',
        path: '/v1/heartbeats',
        summary: 'Read the heartbeat history of a phone',
      },
    ],
  },
]

const active = ref(groups[0]!.id)
const activeGroup = computed(
  () => groups.find((group) => group.id === active.value) ?? groups[0]!,
)
const tabRefs = ref<HTMLButtonElement[]>([])

function onTabKeydown(event: KeyboardEvent, index: number) {
  const keys = ['ArrowRight', 'ArrowDown', 'ArrowLeft', 'ArrowUp']
  if (!keys.includes(event.key)) return
  event.preventDefault()
  const step = event.key === 'ArrowRight' || event.key === 'ArrowDown' ? 1 : -1
  const next = (index + step + groups.length) % groups.length
  active.value = groups[next]!.id
  tabRefs.value[next]?.focus()
}

const capabilities = [
  {
    icon: mdiSend,
    title: 'Send SMS',
    text: 'One request queues a message on your phone.',
  },
  {
    icon: mdiInboxArrowDown,
    title: 'Receive SMS',
    text: 'Incoming texts are stored and pushed to webhooks.',
  },
  {
    icon: mdiProgressCheck,
    title: 'Message status',
    text: 'pending → sent → delivered, or failed and expired.',
  },
  {
    icon: mdiKeyVariant,
    title: 'API authentication',
    text: 'An x-api-key header on every request.',
  },
  {
    icon: mdiPackageVariantClosed,
    title: 'SDKs',
    text: 'Official JavaScript and Go clients.',
  },
  {
    icon: mdiImageOutline,
    title: 'MMS attachments',
    text: 'Attach media URLs to send an MMS.',
  },
]

const baseUrl = computed(() => config.public.apiBaseUrl.replace(/\/$/, ''))
</script>

<template>
  <section id="api" class="hs-section hs-api" aria-labelledby="api-title">
    <div class="hs-container">
      <div class="hs-api-head">
        <LandingSectionHeading
          eyebrow="B · Developer-first REST API"
          heading-id="api-title"
          tone="violet"
        >
          Powerful Messaging APIs.
          <span class="hs-gradient-text">Built for Developers.</span>
        </LandingSectionHeading>
        <div v-reveal="100" class="hs-api-intro">
          <p class="hs-lead">
            Integrate SMS capabilities directly into your applications using
            HTTP APIs and developer-friendly SDKs. JSON in, JSON out, with
            predictable resources for every part of the platform.
          </p>
          <div class="hs-api-links">
            <a
              :href="appStore.appData.documentationUrl"
              class="hs-link"
              target="_blank"
              rel="noopener"
            >
              Documentation <LandingIcon :path="mdiArrowRight" />
            </a>
            <a
              href="https://api.httpsms.com/index.html"
              class="hs-link"
              target="_blank"
              rel="noopener"
            >
              API reference <LandingIcon :path="mdiArrowRight" />
            </a>
          </div>
        </div>
      </div>

      <div v-reveal="120" class="hs-api-console hs-glass">
        <div class="hs-api-console-bar">
          <span class="hs-api-dots" aria-hidden="true"><i /><i /><i /></span>
          <span class="hs-api-host hs-mono">{{ baseUrl }}</span>
          <span class="hs-api-auth hs-mono">
            <LandingIcon :path="mdiKeyVariant" /> x-api-key
          </span>
        </div>
        <div class="hs-api-console-body">
          <div
            class="hs-api-tabs"
            role="tablist"
            aria-label="API resources"
            aria-orientation="vertical"
          >
            <button
              v-for="(group, index) in groups"
              :id="`api-tab-${group.id}`"
              :key="group.id"
              ref="tabRefs"
              type="button"
              role="tab"
              class="hs-api-tab"
              :class="{ 'is-active': group.id === active }"
              :aria-selected="group.id === active"
              :aria-controls="`api-panel-${group.id}`"
              :tabindex="group.id === active ? 0 : -1"
              @click="active = group.id"
              @keydown="onTabKeydown($event, index)"
            >
              {{ group.label }}
              <span class="hs-mono">{{ group.endpoints.length }}</span>
            </button>
          </div>
          <div
            :id="`api-panel-${activeGroup.id}`"
            class="hs-api-panel"
            role="tabpanel"
            :aria-labelledby="`api-tab-${activeGroup.id}`"
          >
            <Transition name="hs-api-swap" mode="out-in">
              <ul :key="activeGroup.id" class="hs-api-endpoints">
                <li
                  v-for="(endpoint, index) in activeGroup.endpoints"
                  :key="endpoint.method + endpoint.path"
                  :style="{ '--i': index }"
                >
                  <span
                    class="hs-api-method"
                    :class="`is-${endpoint.method.toLowerCase()}`"
                    >{{ endpoint.method }}</span
                  >
                  <code class="hs-api-path">{{ endpoint.path }}</code>
                  <span class="hs-api-summary">{{ endpoint.summary }}</span>
                </li>
              </ul>
            </Transition>
          </div>
        </div>
      </div>

      <ul class="hs-api-capabilities">
        <li
          v-for="(item, index) in capabilities"
          :key="item.title"
          v-reveal="index * 60"
        >
          <LandingIcon :path="item.icon" />
          <span>
            <strong>{{ item.title }}</strong>
            {{ item.text }}
          </span>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-api {
  background:
    radial-gradient(
      ellipse 70% 50% at 80% 0%,
      rgb(137 91 255 / 10%),
      transparent 70%
    ),
    linear-gradient(180deg, transparent, var(--hs-bg-2) 40%, transparent);
}

.hs-api-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 24px 64px;
  align-items: end;

  .hs-lead {
    margin-top: 0;
  }
}

.hs-api-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 24px;
  margin-top: 18px;
}

.hs-api-console {
  overflow: hidden;
  margin-top: clamp(40px, 5vw, 64px);
  border-radius: var(--hs-radius-xl);
}

.hs-api-console-bar {
  display: flex;
  gap: 16px;
  align-items: center;
  padding: 14px 20px;
  border-bottom: 1px solid var(--hs-line);
  background: rgb(7 11 20 / 55%);
  font-size: 12.5px;
}

.hs-api-dots {
  display: flex;
  gap: 6px;

  i {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: rgb(154 170 192 / 30%);
  }

  i:first-child {
    background: #ff6b85;
  }

  i:nth-child(2) {
    background: #ffb547;
  }

  i:last-child {
    background: #2ee6a6;
  }
}

.hs-api-host {
  overflow: hidden;
  flex: 1;
  color: var(--hs-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hs-api-auth {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid rgb(137 91 255 / 35%);
  border-radius: 999px;
  color: #c3b0ff;

  svg {
    width: 14px;
    height: 14px;
  }
}

.hs-api-console-body {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  min-height: 340px;
}

.hs-api-tabs {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 16px;
  border-right: 1px solid var(--hs-line);
}

.hs-api-tab {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border: 1px solid transparent;
  border-radius: 12px;
  background: none;
  color: var(--hs-muted);
  font: inherit;
  font-size: 14.5px;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
  transition:
    background-color 0.25s ease,
    color 0.25s ease,
    border-color 0.25s ease;

  span {
    color: var(--hs-dim);
    font-size: 11.5px;
  }

  &:hover {
    background: rgb(255 255 255 / 4%);
    color: var(--hs-text);
  }

  &.is-active {
    border-color: rgb(0 212 255 / 30%);
    background: linear-gradient(
      90deg,
      rgb(0 212 255 / 12%),
      rgb(54 124 255 / 4%)
    );
    color: var(--hs-text);

    span {
      color: var(--hs-cyan);
    }
  }
}

.hs-api-panel {
  padding: 16px clamp(16px, 2vw, 28px);
}

.hs-api-endpoints {
  margin: 0;
  padding: 0;
  list-style: none;

  li {
    display: grid;
    grid-template-columns: 76px minmax(0, auto) minmax(0, 1fr);
    gap: 16px;
    align-items: center;
    padding: 14px 4px;
    border-bottom: 1px solid rgb(154 170 192 / 8%);
    animation: hs-api-row 0.5s var(--hs-ease) both;
    animation-delay: calc(var(--i, 0) * 45ms);
  }

  li:last-child {
    border-bottom: 0;
  }
}

.hs-api-method {
  justify-self: start;
  padding: 4px 8px;
  border-radius: 7px;
  font-family: var(--hs-font-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;

  &.is-get {
    background: rgb(54 124 255 / 16%);
    color: #8fb6ff;
  }

  &.is-post {
    background: rgb(46 230 166 / 14%);
    color: var(--hs-green);
  }

  &.is-put {
    background: rgb(255 181 71 / 14%);
    color: var(--hs-amber);
  }

  &.is-delete {
    background: rgb(255 107 133 / 14%);
    color: var(--hs-red);
  }
}

.hs-api-path {
  color: var(--hs-text);
  font-family: var(--hs-font-mono);
  font-size: 13.5px;
  white-space: nowrap;
}

.hs-api-summary {
  color: var(--hs-muted);
  font-size: 14px;
  text-align: right;
}

.hs-api-capabilities {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1px;
  margin: 40px 0 0;
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-lg);
  background: var(--hs-line);
  list-style: none;

  li {
    display: flex;
    gap: 14px;
    align-items: flex-start;
    padding: 22px 24px;
    background: var(--hs-bg);
    color: var(--hs-muted);
    font-size: 14px;
    line-height: 1.55;
  }

  strong {
    display: block;
    margin-bottom: 2px;
    color: var(--hs-text);
    font-size: 15px;
    font-weight: 600;
  }

  svg {
    flex: none;
    width: 22px;
    height: 22px;
    margin-top: 1px;
    color: #b9a0ff;
  }
}

.hs-api-swap-enter-active,
.hs-api-swap-leave-active {
  transition: opacity 0.18s ease;
}

.hs-api-swap-enter-from,
.hs-api-swap-leave-to {
  opacity: 0;
}

@keyframes hs-api-row {
  from {
    opacity: 0;
    transform: translateY(8px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

@media (width <= 1145px) {
  .hs-api-head {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-api-endpoints li {
    grid-template-columns: 76px minmax(0, 1fr);
    row-gap: 4px;
  }

  .hs-api-summary {
    grid-column: 2;
    text-align: left;
  }

  .hs-api-capabilities {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 700px) {
  .hs-api-console-body {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-api-tabs {
    flex-direction: row;
    overflow-x: auto;
    border-right: 0;
    border-bottom: 1px solid var(--hs-line);
    scrollbar-width: none;
  }

  .hs-api-tab {
    flex: none;
    gap: 8px;
  }

  .hs-api-auth {
    display: none;
  }

  .hs-api-endpoints li {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-api-summary {
    grid-column: 1;
  }

  .hs-api-path {
    overflow-wrap: anywhere;
    white-space: normal;
  }

  .hs-api-capabilities {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-api-endpoints li {
    animation: none;
  }
}
</style>
