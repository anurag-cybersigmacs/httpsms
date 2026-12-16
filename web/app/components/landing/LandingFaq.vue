<script setup lang="ts">
import { mdiPlus, mdiEmailOutline, mdiForumOutline } from '@mdi/js'

withDefaults(defineProps<{ headingTag?: 'h1' | 'h2' }>(), {
  headingTag: 'h2',
})

const appStore = useAppStore()
const docsUrl = computed(() => appStore.appData.documentationUrl)

interface Faq {
  id: string
  question: string
  answer: string[]
}

const faqs = computed<Faq[]>(() => [
  {
    id: 'iphone',
    question: 'Can I install the application on my iPhone?',
    answer: [
      'No. The gateway app runs only on Android, because iOS does not allow third-party apps to send and receive SMS on your behalf. You can still use the dashboard and the API from any device, including an iPhone.',
    ],
  },
  {
    id: 'android-version',
    question: "What's the minimum supported Android version?",
    answer: [
      'Android 9 (Pie) or newer. An old Android phone you no longer use makes an excellent dedicated gateway.',
    ],
  },
  {
    id: 'unlimited',
    question: 'Can I send unlimited messages per month?',
    answer: appStore.billingEnabled
      ? [
          'We have plans for up to 200,000 SMS messages per month. If you need more, send us an email and we will create a custom plan for you.',
        ]
      : [
          'Yes. There is no monthly message limit on this installation. In practice you are limited by the SMS allowance of your mobile plan and by the send rate you choose for each phone.',
        ],
  },
  {
    id: 'sender',
    question: 'Can I change the sender of the SMS message?',
    answer: [
      'No. Messages are sent by the SIM card in your phone, so recipients see your phone number as the sender. Brand names or other alphanumeric sender IDs are not supported.',
    ],
  },
  {
    id: 'how',
    question: 'How does httpSMS work?',
    answer: [
      'Your application calls the httpSMS API. The platform queues the message and notifies the Android app on your phone, which sends it as a normal SMS through your SIM card and reports the status back.',
      'Messages your phone receives are uploaded to the platform, shown in the dashboard and forwarded to your webhooks.',
    ],
  },
  {
    id: 'api-key',
    question: 'How do I obtain an API key?',
    answer: [
      'Create a free account and open Settings: your API key is shown there, and you can rotate it at any time. You can also create separate phone API keys for your devices on the Phone API Keys page.',
    ],
  },
  {
    id: 'multiple-phones',
    question: 'Can I connect multiple Android phones?',
    answer: [
      'Yes. Install the app on each phone and sign in. Every phone keeps its own number, send rate, SIM and schedule, and you choose the sending phone with the from field of each request. Messages are not balanced across phones automatically.',
    ],
  },
  {
    id: 'incoming',
    question: 'How can I receive incoming SMS?',
    answer: [
      'Texts that arrive on your phone appear in the dashboard and are available through the API. To react in real time, add a webhook subscribed to the message.phone.received event.',
    ],
  },
  {
    id: 'bulk',
    question: 'Does httpSMS support bulk messaging?',
    answer: [
      'Yes. Upload a CSV or Excel file with up to 1,000 messages from the Bulk Messages page, or call POST /v1/messages/bulk-send from your code. Templates are available in the bulk SMS section of this page.',
    ],
  },
  {
    id: 'webhooks',
    question: 'How do I configure webhooks?',
    answer: [
      'Open Settings, add your endpoint URL, then choose the events and phones it should receive. Optionally set a signing key so every request carries a JWT in the Authorization header. Webhooks can also be managed with the /v1/webhooks API.',
    ],
  },
  {
    id: 'open-source',
    question: 'Is httpSMS open source?',
    answer: [
      'Yes. The API, the Android app and the web dashboard are open source under the AGPL-3.0 license. You can review the code, run your own instance and contribute on GitHub.',
    ],
  },
  {
    id: 'encryption',
    question: 'How does message encryption work?',
    answer: [
      'Set an encryption passphrase in the Android app. Before calling the API, encrypt the message with the same passphrase using AES-256 (the JavaScript and Go SDKs include helpers) and set encrypted to true. The phone decrypts the text just before sending it, and encrypts messages it receives before uploading them.',
      'The SMS itself still travels over the mobile network as a regular text message, which httpSMS cannot encrypt.',
    ],
  },
  {
    id: 'offline',
    question: 'What happens if my Android phone goes offline?',
    answer: [
      'Outgoing messages wait in the queue. The app sends a heartbeat every 15 minutes, and if none arrives for about an hour you receive an email and a phone.heartbeat.offline webhook event.',
      'Messages that are not sent in time are retried according to the phone settings and then marked as expired, which you can also be notified about.',
    ],
  },
  {
    id: 'schedule',
    question: 'Can I schedule SMS messages?',
    answer: [
      'Yes. Set send_at on an API request to send up to 20 days later, fill the SendTime column of a bulk upload, or give a phone a send schedule so messages only go out during the hours you choose.',
    ],
  },
  {
    id: 'docs',
    question: 'Where can I find API documentation?',
    answer: [
      `Guides for setup, features and webhooks are at ${docsUrl.value}, and the API reference lists every endpoint with its parameters and responses.`,
    ],
  },
])

const open = ref<string | null>(null)

function toggle(id: string) {
  open.value = open.value === id ? null : id
}
</script>

<template>
  <section id="faq" class="hs-section hs-faq" aria-labelledby="faq-title">
    <div class="hs-container hs-faq-layout">
      <div class="hs-faq-aside">
        <LandingSectionHeading
          eyebrow="FAQ"
          heading-id="faq-title"
          :tag="headingTag"
        >
          Frequently asked questions
        </LandingSectionHeading>
        <p v-reveal="60" class="hs-faq-help">
          Can't find what you are looking for? Ask the community or read the
          full documentation.
        </p>
        <div v-reveal="100" class="hs-faq-contact">
          <a href="mailto:arnold@httpsms.com" class="hs-chip">
            <LandingIcon :path="mdiEmailOutline" /> Send us an email
          </a>
          <a
            href="https://discord.gg/kGk8HVqeEZ"
            class="hs-chip"
            target="_blank"
            rel="noopener"
          >
            <LandingIcon :path="mdiForumOutline" /> Ask on Discord
          </a>
        </div>
        <div v-reveal="140" class="hs-faq-docs">
          <a :href="docsUrl" class="hs-link" target="_blank" rel="noopener"
            >Documentation</a
          >
          <a
            href="https://api.httpsms.com/index.html"
            class="hs-link"
            target="_blank"
            rel="noopener"
            >API reference</a
          >
        </div>
      </div>

      <div v-reveal="80" class="hs-faq-list">
        <div
          v-for="(faq, index) in faqs"
          :key="faq.id"
          class="hs-faq-item"
          :class="{ 'is-open': open === faq.id }"
        >
          <h3>
            <button
              :id="`faq-q-${faq.id}`"
              type="button"
              class="hs-faq-question"
              :aria-expanded="open === faq.id"
              :aria-controls="`faq-a-${faq.id}`"
              @click="toggle(faq.id)"
            >
              <span class="hs-faq-index hs-mono">{{
                String(index + 1).padStart(2, '0')
              }}</span>
              <span class="hs-faq-text">{{ faq.question }}</span>
              <span class="hs-faq-toggle" aria-hidden="true">
                <LandingIcon :path="mdiPlus" />
              </span>
            </button>
          </h3>
          <div
            :id="`faq-a-${faq.id}`"
            class="hs-faq-answer"
            role="region"
            :aria-labelledby="`faq-q-${faq.id}`"
            :inert="open !== faq.id"
          >
            <div class="hs-faq-answer-inner">
              <p v-for="(paragraph, pIndex) in faq.answer" :key="pIndex">
                {{ paragraph }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-faq-layout {
  display: grid;
  grid-template-columns: minmax(0, 0.75fr) minmax(0, 1.25fr);
  gap: clamp(40px, 6vw, 96px);
  align-items: start;
}

.hs-faq-aside {
  position: sticky;
  top: calc(var(--hs-nav-h) + 40px);
}

.hs-faq-help {
  margin: 20px 0 0;
  color: var(--hs-muted);
  line-height: 1.65;
}

.hs-faq-contact {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 24px;

  .hs-chip {
    padding: 9px 14px;
    text-decoration: none;
    transition: border-color 0.25s ease;
  }

  .hs-chip:hover {
    border-color: rgb(0 212 255 / 45%);
  }
}

.hs-faq-docs {
  display: flex;
  gap: 20px;
  margin-top: 22px;
  font-size: 14.5px;
}

.hs-faq-list {
  border-top: 1px solid var(--hs-line);
}

.hs-faq-item {
  border-bottom: 1px solid var(--hs-line);

  h3 {
    margin: 0;
  }
}

.hs-faq-question {
  display: grid;
  grid-template-columns: 38px minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
  width: 100%;
  padding: 22px 4px;
  border: 0;
  background: none;
  color: var(--hs-text);
  font: inherit;
  text-align: left;
  cursor: pointer;

  &:hover .hs-faq-text {
    color: #fff;
  }

  &:hover .hs-faq-toggle {
    border-color: rgb(0 212 255 / 50%);
  }
}

.hs-faq-index {
  color: var(--hs-dim);
  font-size: 12px;
  transition: color 0.3s ease;
}

.hs-faq-text {
  color: #dbe4f3;
  font-family: var(--hs-font-display);
  font-size: clamp(1.02rem, 0.96rem + 0.3vw, 1.18rem);
  font-weight: 500;
  line-height: 1.4;
  transition: color 0.2s ease;
}

.hs-faq-toggle {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 50%;
  color: var(--hs-cyan);
  transition:
    transform 0.4s var(--hs-ease),
    border-color 0.25s ease,
    background-color 0.25s ease;

  svg {
    width: 18px;
    height: 18px;
  }
}

.hs-faq-answer {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.45s var(--hs-ease);
}

.hs-faq-answer-inner {
  min-height: 0;
  overflow: hidden;

  p {
    max-width: 68ch;
    margin: 0 0 14px 50px;
    color: var(--hs-muted);
    line-height: 1.7;
  }

  p:last-child {
    margin-bottom: 24px;
  }
}

.hs-faq-item.is-open {
  .hs-faq-answer {
    grid-template-rows: 1fr;
  }

  .hs-faq-toggle {
    border-color: rgb(0 212 255 / 55%);
    background: rgb(0 212 255 / 10%);
    transform: rotate(45deg);
  }

  .hs-faq-index {
    color: var(--hs-cyan);
  }
}

@media (width <= 1145px) {
  .hs-faq-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-faq-aside {
    position: static;
  }
}

@media (width <= 600px) {
  .hs-faq-question {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .hs-faq-index {
    display: none;
  }

  .hs-faq-answer-inner p {
    margin-left: 4px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-faq-answer,
  .hs-faq-toggle {
    transition: none;
  }
}
</style>
