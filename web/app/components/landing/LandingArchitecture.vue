<script setup lang="ts">
import {
  mdiCellphone,
  mdiShieldLockOutline,
  mdiServerNetwork,
  mdiApi,
  mdiWebhook,
  mdiFileTableOutline,
  mdiCalendarClockOutline,
  mdiRobotOutline,
  mdiAccountGroupOutline,
  mdiArrowRight,
} from '@mdi/js'

type NodeId =
  | 'phone'
  | 'api'
  | 'platform'
  | 'rest'
  | 'webhooks'
  | 'bulk'
  | 'scheduling'
  | 'automation'
  | 'recipients'

interface ArchNode {
  id: NodeId
  icon: string
  title: string
  caption: string
  detail: string
  facts: string[]
  link?: { label: string; to: string }
}

const nodes: Record<NodeId, ArchNode> = {
  phone: {
    id: 'phone',
    icon: mdiCellphone,
    title: 'Android phone',
    caption: 'Your SIM card',
    detail:
      'The companion app turns the phone into the gateway. Your SIM sends and receives the actual SMS, so recipients see your number.',
    facts: ['Android 9 or newer', 'SIM 1 or SIM 2', 'Heartbeat every 15 min'],
    link: { label: 'How it works', to: '/#how-it-works' },
  },
  api: {
    id: 'api',
    icon: mdiShieldLockOutline,
    title: 'Secure API connection',
    caption: 'HTTPS · API keys',
    detail:
      'The phone authenticates with your API key or a dedicated phone API key over HTTPS. A push notification wakes it when a message is waiting.',
    facts: ['x-api-key header', 'Per-phone pk_ keys', 'Optional AES-256'],
    link: { label: 'Privacy & encryption', to: '/platform#privacy' },
  },
  platform: {
    id: 'platform',
    icon: mdiServerNetwork,
    title: 'SigmaMsg platform',
    caption: 'Queue · Storage · Events',
    detail:
      'The core stores every message, runs the send queue, applies rates and schedules, and turns every status change into an event.',
    facts: [
      'Send queue per phone',
      'Retries and expiry',
      'Open source, self-hostable',
    ],
    link: { label: 'Open source', to: '/platform#open-source' },
  },
  rest: {
    id: 'rest',
    icon: mdiApi,
    title: 'REST API',
    caption: 'Send · Read · Manage',
    detail:
      'JSON endpoints for messages, threads, webhooks, phones and heartbeats, callable from any language over plain HTTPS.',
    facts: ['POST /v1/messages/send', 'Message status', 'MMS attachments'],
    link: { label: 'REST API', to: '/developers#api' },
  },
  webhooks: {
    id: 'webhooks',
    icon: mdiWebhook,
    title: 'Webhooks',
    caption: '8 event types',
    detail:
      'Events such as received, sent, delivered and failed are POSTed to your endpoints as CloudEvents, optionally signed with a JWT.',
    facts: [
      'CloudEvents JSON',
      'X-Event-Type header',
      'Retry and email alerts',
    ],
    link: { label: 'Webhooks', to: '/developers#webhooks' },
  },
  bulk: {
    id: 'bulk',
    icon: mdiFileTableOutline,
    title: 'Bulk messaging',
    caption: 'CSV · Excel',
    detail:
      'Upload a spreadsheet of up to 1,000 messages and follow the progress of each upload from the dashboard.',
    facts: ['Up to 1,000 rows', 'Per-row content', 'Progress tracking'],
    link: { label: 'Bulk SMS', to: '/features#bulk-sms' },
  },
  scheduling: {
    id: 'scheduling',
    icon: mdiCalendarClockOutline,
    title: 'Scheduling',
    caption: 'send_at · windows',
    detail:
      'Schedule messages up to 20 days ahead and keep each phone inside its own sending windows and rate.',
    facts: ['Up to 20 days ahead', 'Send schedules', '0–30 messages/min'],
    link: { label: 'Scheduling', to: '/features#scheduling' },
  },
  automation: {
    id: 'automation',
    icon: mdiRobotOutline,
    title: 'Automation',
    caption: 'Zapier · Discord',
    detail:
      'Connect no-code tools through Zapier and the HTTP API, or forward incoming messages to a Discord channel.',
    facts: ['Zapier webhooks', 'Google Sheets', 'Discord webhook URLs'],
    link: { label: 'Integrations', to: '/solutions#integrations' },
  },
  recipients: {
    id: 'recipients',
    icon: mdiAccountGroupOutline,
    title: 'Recipient applications',
    caption: 'People and systems',
    detail:
      'Customers receive a standard SMS on any phone, while your own applications receive replies and status updates in real time.',
    facts: ['Any mobile phone', 'Your servers', 'Your no-code workflows'],
  },
}

const modules: NodeId[] = [
  'rest',
  'webhooks',
  'bulk',
  'scheduling',
  'automation',
]

const stage = ref<HTMLElement | null>(null)
const nodeEls = new Map<string, HTMLElement>()
const active = ref<NodeId>('platform')
const activeNode = computed(() => nodes[active.value])
const paths = ref<{ id: string; d: string; from: string; to: string }[]>([])
const size = ref({ w: 0, h: 0 })
const compact = ref(false)
const animate = ref(true)

function setNodeRef(id: string) {
  return (el: unknown) => {
    if (el instanceof HTMLElement) nodeEls.set(id, el)
    else nodeEls.delete(id)
  }
}

function box(el: HTMLElement, root: HTMLElement) {
  let x = 0
  let y = 0
  let node: HTMLElement | null = el
  while (node && node !== root) {
    x += node.offsetLeft
    y += node.offsetTop
    node = node.offsetParent as HTMLElement | null
  }
  return { x, y, w: el.offsetWidth, h: el.offsetHeight }
}

function edgeList(): [string, string][] {
  if (compact.value) {
    return [
      ['phone', 'api'],
      ['api', 'platform'],
      ['platform', 'modules'],
      ['modules', 'recipients'],
    ]
  }
  return [
    ['phone', 'api'],
    ['api', 'platform'],
    ...modules.map((id) => ['platform', id] as [string, string]),
    ...modules.map((id) => [id, 'recipients'] as [string, string]),
  ]
}

function layout() {
  const root = stage.value
  if (!root) return
  size.value = { w: root.offsetWidth, h: root.offsetHeight }
  paths.value = edgeList().flatMap(([from, to]) => {
    const a = nodeEls.get(from)
    const b = nodeEls.get(to)
    if (!a || !b) return []
    const s = box(a, root)
    const t = box(b, root)
    let d: string
    if (t.x >= s.x + s.w - 1) {
      const x1 = s.x + s.w
      const y1 = s.y + s.h / 2
      const x2 = t.x
      const y2 = t.y + t.h / 2
      const mid = (x2 - x1) / 2
      d = `M${x1} ${y1} C${x1 + mid} ${y1} ${x2 - mid} ${y2} ${x2} ${y2}`
    } else {
      const x1 = s.x + s.w / 2
      const y1 = s.y + s.h
      const x2 = t.x + t.w / 2
      const y2 = t.y
      const mid = (y2 - y1) / 2
      d = `M${x1} ${y1} C${x1} ${y1 + mid} ${x2} ${y2 - mid} ${x2} ${y2}`
    }
    return [{ id: `${from}-${to}`, d, from, to }]
  })
}

function isLit(path: { from: string; to: string }) {
  const id = active.value
  const inModules = (modules as string[]).includes(id)
  return (
    path.from === id ||
    path.to === id ||
    (inModules && (path.from === 'modules' || path.to === 'modules'))
  )
}

let resizeObserver: ResizeObserver | null = null
let media: MediaQueryList | null = null

function onMedia() {
  compact.value = Boolean(media?.matches)
  nextTick(layout)
}

onMounted(() => {
  animate.value = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
  media = window.matchMedia('(width < 840px)')
  media.addEventListener('change', onMedia)
  compact.value = media.matches
  resizeObserver = new ResizeObserver(() => layout())
  if (stage.value) resizeObserver.observe(stage.value)
  nextTick(layout)
  document.fonts?.ready.then(layout).catch(() => {})
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  media?.removeEventListener('change', onMedia)
})
</script>

<template>
  <section
    id="architecture"
    class="hs-section hs-arch"
    aria-labelledby="arch-title"
  >
    <div class="hs-arch-floor" aria-hidden="true" />
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="Platform architecture"
        heading-id="arch-title"
        lead="Follow a message through the system. Select any part of the diagram to see what it does."
      >
        One Device.
        <span class="hs-gradient-text">An Entire Messaging Ecosystem.</span>
      </LandingSectionHeading>

      <div v-reveal="100" class="hs-arch-shell">
        <div
          ref="stage"
          class="hs-arch-stage"
          :class="{ 'is-compact': compact }"
        >
          <svg
            class="hs-arch-lines"
            :viewBox="`0 0 ${size.w} ${size.h}`"
            :width="size.w"
            :height="size.h"
            aria-hidden="true"
          >
            <defs>
              <linearGradient id="hs-arch-gradient" x1="0" x2="1" y1="0" y2="1">
                <stop offset="0" stop-color="#00d4ff" />
                <stop offset="1" stop-color="#895bff" />
              </linearGradient>
            </defs>
            <g
              v-for="path in paths"
              :key="path.id"
              :class="{ 'is-lit': isLit(path) }"
            >
              <path class="hs-arch-base" :d="path.d" />
              <path class="hs-arch-flow" :d="path.d" />
              <circle v-if="animate" class="hs-arch-packet" r="3.5">
                <animateMotion
                  :dur="`${2.6 + (path.id.length % 5) * 0.35}s`"
                  repeatCount="indefinite"
                  :path="path.d"
                />
              </circle>
            </g>
          </svg>

          <div class="hs-arch-col">
            <button
              :ref="setNodeRef('phone')"
              type="button"
              class="hs-arch-node is-device"
              :class="{ 'is-active': active === 'phone' }"
              :aria-pressed="active === 'phone'"
              aria-controls="arch-detail"
              @click="active = 'phone'"
              @mouseenter="active = 'phone'"
              @focus="active = 'phone'"
            >
              <span class="hs-arch-icon"
                ><LandingIcon :path="nodes.phone.icon"
              /></span>
              <strong>{{ nodes.phone.title }}</strong>
              <small>{{ nodes.phone.caption }}</small>
            </button>
          </div>

          <div class="hs-arch-col">
            <button
              :ref="setNodeRef('api')"
              type="button"
              class="hs-arch-node"
              :class="{ 'is-active': active === 'api' }"
              :aria-pressed="active === 'api'"
              aria-controls="arch-detail"
              @click="active = 'api'"
              @mouseenter="active = 'api'"
              @focus="active = 'api'"
            >
              <span class="hs-arch-icon"
                ><LandingIcon :path="nodes.api.icon"
              /></span>
              <strong>{{ nodes.api.title }}</strong>
              <small>{{ nodes.api.caption }}</small>
            </button>
          </div>

          <div class="hs-arch-col">
            <button
              :ref="setNodeRef('platform')"
              type="button"
              class="hs-arch-node is-core"
              :class="{ 'is-active': active === 'platform' }"
              :aria-pressed="active === 'platform'"
              aria-controls="arch-detail"
              @click="active = 'platform'"
              @mouseenter="active = 'platform'"
              @focus="active = 'platform'"
            >
              <span class="hs-arch-core" aria-hidden="true">
                <i /><i /><i />
                <LandingIcon :path="nodes.platform.icon" />
              </span>
              <strong>{{ nodes.platform.title }}</strong>
              <small>{{ nodes.platform.caption }}</small>
            </button>
          </div>

          <div :ref="setNodeRef('modules')" class="hs-arch-col hs-arch-modules">
            <button
              v-for="id in modules"
              :key="id"
              :ref="setNodeRef(id)"
              type="button"
              class="hs-arch-node is-module"
              :class="{ 'is-active': active === id }"
              :aria-pressed="active === id"
              aria-controls="arch-detail"
              @click="active = id"
              @mouseenter="active = id"
              @focus="active = id"
            >
              <span class="hs-arch-icon"
                ><LandingIcon :path="nodes[id].icon"
              /></span>
              <span class="hs-arch-module-text">
                <strong>{{ nodes[id].title }}</strong>
                <small>{{ nodes[id].caption }}</small>
              </span>
            </button>
          </div>

          <div class="hs-arch-col">
            <button
              :ref="setNodeRef('recipients')"
              type="button"
              class="hs-arch-node is-device"
              :class="{ 'is-active': active === 'recipients' }"
              :aria-pressed="active === 'recipients'"
              aria-controls="arch-detail"
              @click="active = 'recipients'"
              @mouseenter="active = 'recipients'"
              @focus="active = 'recipients'"
            >
              <span class="hs-arch-icon"
                ><LandingIcon :path="nodes.recipients.icon"
              /></span>
              <strong>{{ nodes.recipients.title }}</strong>
              <small>{{ nodes.recipients.caption }}</small>
            </button>
          </div>
        </div>

        <div id="arch-detail" class="hs-arch-detail" aria-live="polite">
          <Transition name="hs-arch-fade" mode="out-in">
            <div :key="activeNode.id" class="hs-arch-detail-inner">
              <div>
                <p class="hs-arch-detail-kicker hs-mono">Selected</p>
                <h3>{{ activeNode.title }}</h3>
                <p>{{ activeNode.detail }}</p>
              </div>
              <ul>
                <li v-for="fact in activeNode.facts" :key="fact">{{ fact }}</li>
              </ul>
              <NuxtLink
                v-if="activeNode.link"
                :to="activeNode.link.to"
                class="hs-link"
              >
                {{ activeNode.link.label }}
                <LandingIcon :path="mdiArrowRight" />
              </NuxtLink>
            </div>
          </Transition>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-arch {
  overflow: hidden;
  background:
    radial-gradient(
      ellipse 60% 50% at 50% 55%,
      rgb(54 124 255 / 14%),
      transparent 70%
    ),
    var(--hs-bg);
}

.hs-arch-floor {
  position: absolute;
  right: -20%;
  bottom: 0;
  left: -20%;
  height: 55%;
  background-image:
    linear-gradient(rgb(0 212 255 / 10%) 1px, transparent 1px),
    linear-gradient(90deg, rgb(0 212 255 / 10%) 1px, transparent 1px);
  background-repeat: repeat;
  background-size: 56px 56px;
  mask-image: linear-gradient(180deg, transparent, #000 60%, transparent);
  transform: perspective(700px) rotateX(62deg);
  transform-origin: bottom;
  pointer-events: none;
}

.hs-arch-shell {
  position: relative;
  margin-top: clamp(44px, 5vw, 72px);
  padding: clamp(20px, 3vw, 40px);
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-xl);
  background: rgb(9 15 28 / 72%);
  box-shadow:
    0 60px 120px -60px rgb(0 0 0 / 95%),
    inset 0 1px 0 rgb(255 255 255 / 5%);
  backdrop-filter: blur(14px);
}

.hs-arch-stage {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr 1.15fr 1.25fr 1fr;
  gap: clamp(28px, 4vw, 64px);
  align-items: center;
  min-height: 420px;
}

.hs-arch-lines {
  position: absolute;
  top: 0;
  left: 0;
  overflow: visible;
  pointer-events: none;
}

.hs-arch-base {
  fill: none;
  stroke: rgb(154 170 192 / 18%);
  stroke-width: 1.5;
}

.hs-arch-flow {
  fill: none;
  stroke: url('#hs-arch-gradient');
  stroke-dasharray: 6 14;
  stroke-linecap: round;
  stroke-width: 2;
  opacity: 0.35;
  animation: hs-dash 6s linear infinite;
  transition: opacity 0.4s ease;
}

.hs-arch-packet {
  fill: #9ff0ff;
  opacity: 0;
  filter: drop-shadow(0 0 6px #00d4ff);
  transition: opacity 0.4s ease;
}

.is-lit {
  .hs-arch-flow {
    opacity: 1;
  }

  .hs-arch-base {
    stroke: rgb(0 212 255 / 35%);
  }

  .hs-arch-packet {
    opacity: 1;
  }
}

.hs-arch-col {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: center;
}

.hs-arch-modules {
  flex-direction: column;
  gap: 12px;
}

.hs-arch-node {
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-items: center;
  width: 100%;
  max-width: 200px;
  padding: 18px 14px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 18px;
  background: linear-gradient(180deg, #13223b, #0c1628);
  box-shadow: 0 24px 40px -24px rgb(0 0 0 / 90%);
  color: var(--hs-text);
  font: inherit;
  text-align: center;
  cursor: pointer;
  transition:
    border-color 0.3s ease,
    box-shadow 0.3s ease,
    background-color 0.3s ease;

  strong {
    font-size: 14.5px;
    font-weight: 600;
    line-height: 1.3;
  }

  small {
    color: var(--hs-muted);
    font-family: var(--hs-font-mono);
    font-size: 11px;
  }

  &:hover,
  &.is-active {
    border-color: rgb(0 212 255 / 60%);
    box-shadow:
      0 24px 40px -24px rgb(0 0 0 / 90%),
      0 0 0 4px rgb(0 212 255 / 10%),
      0 0 40px -10px rgb(0 212 255 / 55%);
  }

  &.is-module {
    flex-direction: row;
    gap: 12px;
    max-width: 230px;
    padding: 10px 14px;
    border-radius: 14px;
    text-align: left;

    .hs-arch-icon {
      width: 34px;
      height: 34px;
      border-radius: 10px;
    }
  }
}

.hs-arch-module-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.hs-arch-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 46px;
  height: 46px;
  border: 1px solid rgb(0 212 255 / 30%);
  border-radius: 14px;
  background: linear-gradient(
    145deg,
    rgb(0 212 255 / 18%),
    rgb(137 91 255 / 12%)
  );
  color: var(--hs-cyan);

  svg {
    width: 22px;
    height: 22px;
  }
}

.hs-arch-node.is-core {
  max-width: 220px;
  padding: 24px 16px;
  border-color: rgb(137 91 255 / 45%);
  background:
    radial-gradient(circle at 50% 30%, rgb(54 124 255 / 28%), transparent 70%),
    linear-gradient(180deg, #172748, #0c1628);
}

.hs-arch-core {
  position: relative;
  display: grid;
  place-items: center;
  width: 92px;
  height: 92px;
  margin-bottom: 6px;
  perspective: 300px;

  svg {
    position: relative;
    width: 34px;
    height: 34px;
    color: #fff;
    filter: drop-shadow(0 0 10px rgb(0 212 255 / 80%));
  }

  i {
    position: absolute;
    inset: 0;
    border: 1.5px solid rgb(0 212 255 / 55%);
    border-radius: 50%;
    animation: hs-arch-ring 7s linear infinite;
  }

  i:nth-child(2) {
    inset: 10px;
    border-color: rgb(137 91 255 / 65%);
    animation-duration: 9s;
    animation-direction: reverse;
  }

  i:nth-child(3) {
    inset: 22px;
    border-style: dashed;
    border-color: rgb(54 124 255 / 70%);
    animation-duration: 12s;
  }
}

@keyframes hs-arch-ring {
  from {
    transform: rotateX(68deg) rotateZ(0deg);
  }

  to {
    transform: rotateX(68deg) rotateZ(360deg);
  }
}

.hs-arch-detail {
  margin-top: 28px;
  padding-top: 24px;
  border-top: 1px solid var(--hs-line);
}

.hs-arch-detail-inner {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr) auto;
  gap: 20px 40px;
  align-items: center;

  h3 {
    margin: 0;
    font-family: var(--hs-font-display);
    font-size: 1.35rem;
    font-weight: 600;
  }

  p:not(.hs-arch-detail-kicker) {
    margin: 6px 0 0;
    color: var(--hs-muted);
    line-height: 1.6;
  }

  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    padding: 6px 12px;
    border: 1px solid var(--hs-line-strong);
    border-radius: 999px;
    color: #d4ddec;
    font-size: 12.5px;
  }
}

.hs-arch-detail-kicker {
  margin: 0 0 4px;
  color: var(--hs-cyan);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-arch-fade-enter-active,
.hs-arch-fade-leave-active {
  transition:
    opacity 0.2s ease,
    transform 0.2s ease;
}

.hs-arch-fade-enter-from,
.hs-arch-fade-leave-to {
  opacity: 0;
  transform: translateY(6px);
}

@media (width <= 1145px) {
  .hs-arch-stage {
    gap: 28px;
  }

  .hs-arch-node.is-module small {
    display: none;
  }

  .hs-arch-detail-inner {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width < 840px) {
  .hs-arch-stage {
    grid-template-columns: minmax(0, 1fr);
    gap: 44px;
    min-height: 0;
  }

  .hs-arch-node {
    max-width: 320px;
  }

  .hs-arch-modules {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    padding: 14px;
    border: 1px dashed rgb(0 212 255 / 25%);
    border-radius: 20px;
  }

  .hs-arch-node.is-module {
    max-width: none;
  }

  .hs-arch-node.is-module:last-child {
    grid-column: 1 / -1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-arch-flow,
  .hs-arch-core i {
    animation: none;
  }
}
</style>
