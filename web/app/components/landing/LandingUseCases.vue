<script setup lang="ts">
import {
  mdiArrowRight,
  mdiBellRingOutline,
  mdiBullhornOutline,
  mdiMessageReplyTextOutline,
  mdiRobotOutline,
  mdiServerSecurity,
  mdiHeartPulse,
} from '@mdi/js'

interface UseCase {
  id: string
  icon: string
  title: string
  text: string
  uses: string[]
  preview: { from: 'in' | 'out' | 'code'; text: string }[]
  link: { label: string; to: string }
}

// Every pattern below uses features that exist in this codebase; the message
// previews are sample text.
const useCases: UseCase[] = [
  {
    id: 'alerts',
    icon: mdiBellRingOutline,
    title: 'Alerts & notifications',
    text: 'Send login codes, order updates and system alerts from your own backend with a single POST /v1/messages/send request.',
    uses: ['REST API', 'JavaScript & Go SDKs'],
    preview: [{ from: 'out', text: 'Your login code is 482913' }],
    link: { label: 'See the code examples', to: '/developers#code-examples' },
  },
  {
    id: 'campaigns',
    icon: mdiBullhornOutline,
    title: 'Campaigns & reminders',
    text: 'Upload a CSV or Excel file with up to 1,000 recipients, give every row its own text and schedule rows for later.',
    uses: ['Bulk SMS', 'Scheduling', 'Contacts'],
    preview: [{ from: 'out', text: 'Hi Ana, your table is ready at 19:00' }],
    link: { label: 'Bulk SMS campaigns', to: '/features#bulk-sms' },
  },
  {
    id: 'conversations',
    icon: mdiMessageReplyTextOutline,
    title: 'Two-way conversations',
    text: 'Replies land in message threads on the dashboard and reach your app as message.phone.received events, so you can answer by hand or in code.',
    uses: ['Message threads', 'Webhooks'],
    preview: [
      { from: 'in', text: 'Can I move my booking to Friday?' },
      { from: 'out', text: 'Done! See you on Friday.' },
    ],
    link: { label: 'Webhook events', to: '/developers#webhooks' },
  },
  {
    id: 'automation',
    icon: mdiRobotOutline,
    title: 'No-code automation',
    text: 'Text a customer when an order comes in or a new row appears in Google Sheets, with a Zapier workflow and no code to maintain.',
    uses: ['Zapier', 'Google Sheets'],
    preview: [{ from: 'out', text: 'Order #2048 has shipped.' }],
    link: { label: 'Integration flows', to: '/solutions#integrations' },
  },
  {
    id: 'monitoring-alerts',
    icon: mdiHeartPulse,
    title: 'Operations monitoring',
    text: 'Get an email when a phone stops sending heartbeats, and feed phone.heartbeat.offline events into your own alerting.',
    uses: ['Heartbeats', 'Email alerts', 'Webhooks'],
    preview: [{ from: 'code', text: 'phone.heartbeat.offline' }],
    link: { label: 'Device monitoring', to: '/features#monitoring' },
  },
  {
    id: 'self-hosted',
    icon: mdiServerSecurity,
    title: 'Self-hosted messaging',
    text: 'Run the API and the dashboard on your own servers and point the Android app at them, so messages and keys stay on infrastructure you control.',
    uses: ['Open source', 'AGPL-3.0'],
    preview: [{ from: 'code', text: 'docker compose up -d' }],
    link: { label: 'Open-source code', to: '/platform#open-source' },
  },
]
</script>

<template>
  <section
    id="use-cases"
    class="hs-section hs-cases"
    aria-labelledby="use-cases-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        eyebrow="Use cases"
        heading-id="use-cases-title"
        align="center"
        lead="Common ways teams put httpSMS to work, and the features each one relies on."
      >
        One gateway.
        <span class="hs-gradient-text">Many ways to use it.</span>
      </LandingSectionHeading>

      <ul class="hs-cases-grid">
        <li
          v-for="(item, index) in useCases"
          :id="item.id"
          :key="item.id"
          v-reveal="(index % 3) * 80"
          class="hs-case"
        >
          <div class="hs-case-top">
            <span class="hs-case-icon"><LandingIcon :path="item.icon" /></span>
            <ul class="hs-case-uses" aria-label="Uses">
              <li v-for="use in item.uses" :key="use">{{ use }}</li>
            </ul>
          </div>

          <h3>{{ item.title }}</h3>
          <p>{{ item.text }}</p>

          <div class="hs-case-preview" aria-hidden="true">
            <span
              v-for="line in item.preview"
              :key="line.text"
              class="hs-case-line"
              :class="`is-${line.from}`"
            >
              {{ line.text }}
            </span>
          </div>

          <NuxtLink :to="item.link.to" class="hs-link">
            {{ item.link.label }}
            <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-cases-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
  margin: clamp(40px, 5vw, 64px) 0 0;
  padding: 0;
  list-style: none;
}

.hs-case {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 26px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-lg);
  background:
    radial-gradient(circle at 100% 0%, rgb(54 124 255 / 12%), transparent 55%),
    linear-gradient(180deg, var(--hs-card), rgb(12 20 36 / 70%));
  scroll-margin-top: calc(var(--hs-nav-h) + 24px);
  transition:
    border-color 0.3s ease,
    box-shadow 0.5s var(--hs-ease);

  &:hover,
  &:target {
    border-color: rgb(0 212 255 / 35%);
    box-shadow: 0 30px 60px -40px rgb(0 212 255 / 45%);
  }

  h3 {
    margin: 20px 0 0;
    font-family: var(--hs-font-display);
    font-size: 1.3rem;
    font-weight: 600;
    letter-spacing: -0.02em;
  }

  > p {
    flex: 1;
    margin: 10px 0 0;
    color: var(--hs-muted);
    font-size: 15px;
    line-height: 1.65;
  }

  .hs-link {
    margin-top: 20px;
  }
}

.hs-case-top {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  justify-content: space-between;
}

.hs-case-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 46px;
  height: 46px;
  border: 1px solid rgb(0 212 255 / 30%);
  border-radius: 14px;
  background: radial-gradient(circle at 30% 20%, #133457, #0a1426);
  color: var(--hs-cyan);

  :deep(svg) {
    width: 22px;
    height: 22px;
  }
}

.hs-case-uses {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  justify-content: flex-end;
  margin: 0;
  padding: 0;
  list-style: none;

  li {
    padding: 4px 9px;
    border: 1px solid var(--hs-line);
    border-radius: 999px;
    color: var(--hs-dim);
    font-family: var(--hs-font-mono);
    font-size: 11px;
  }
}

.hs-case-preview {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 20px;
  padding: 16px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius);
  background: rgb(7 11 20 / 60%);
}

.hs-case-line {
  max-width: 86%;
  padding: 8px 12px;
  border-radius: 14px;
  font-size: 13.5px;
  line-height: 1.4;

  &.is-out {
    align-self: flex-end;
    border-bottom-right-radius: 4px;
    background: linear-gradient(135deg, var(--hs-blue), #2a9dff);
    color: #fff;
  }

  &.is-in {
    align-self: flex-start;
    border-bottom-left-radius: 4px;
    background: var(--hs-card-2);
    color: #d4ddec;
  }

  &.is-code {
    align-self: stretch;
    max-width: none;
    border-radius: 8px;
    background: rgb(137 91 255 / 10%);
    color: #cdbbff;
    font-family: var(--hs-font-mono);
    font-size: 12.5px;
  }
}

@media (width <= 1145px) {
  .hs-cases-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 680px) {
  .hs-cases-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-case {
    padding: 22px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-case {
    transition: none;
  }
}
</style>
