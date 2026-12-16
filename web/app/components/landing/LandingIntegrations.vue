<script setup lang="ts">
import {
  mdiCartOutline,
  mdiGoogleSpreadsheet,
  mdiServerOutline,
  mdiMessageProcessingOutline,
  mdiCellphoneMessage,
  mdiWebhook,
  mdiArrowRight,
  mdiApi,
} from '@mdi/js'

interface FlowStep {
  icon?: string
  image?: string
  label: string
  detail: string
}

const flows: {
  id: string
  title: string
  text: string
  steps: FlowStep[]
  link: { label: string; to: string }
}[] = [
  {
    id: 'commerce',
    title: 'E-commerce notifications',
    text: 'Send a personalised SMS each time someone places an order in your online store, using a Zapier trigger and an HTTP request to the API.',
    steps: [
      { icon: mdiCartOutline, label: 'Online store', detail: 'New order' },
      {
        image: '/img/zapier-logo.svg',
        label: 'Zapier',
        detail: 'Webhooks step',
      },
      { icon: mdiCellphoneMessage, label: 'httpSMS', detail: 'Your phone' },
      {
        icon: mdiMessageProcessingOutline,
        label: 'Customer',
        detail: 'Order SMS',
      },
    ],
    link: {
      label: 'Zapier integration guide',
      to: '/blog/send-sms-when-new-row-is-added-to-google-sheets-using-zapier',
    },
  },
  {
    id: 'sheets',
    title: 'Spreadsheet automation',
    text: 'Text a contact automatically when a new row is added to a Google Sheet. No code: the whole flow is configured in Zapier.',
    steps: [
      {
        icon: mdiGoogleSpreadsheet,
        label: 'Google Sheets',
        detail: 'New row',
      },
      { image: '/img/zapier-logo.svg', label: 'Zapier', detail: 'Automation' },
      { icon: mdiCellphoneMessage, label: 'httpSMS', detail: 'Send SMS' },
    ],
    link: {
      label: 'Google Sheets walkthrough',
      to: '/blog/send-sms-when-new-row-is-added-to-google-sheets-using-zapier',
    },
  },
  {
    id: 'server',
    title: 'Your application server',
    text: 'Call the REST API to send, and receive replies and delivery updates on your own webhook endpoint, or in a Discord channel through a Discord webhook URL.',
    steps: [
      { icon: mdiServerOutline, label: 'Your server', detail: 'Any language' },
      { icon: mdiApi, label: 'REST API', detail: 'Outgoing' },
      { icon: mdiCellphoneMessage, label: 'httpSMS', detail: 'Your phone' },
      { icon: mdiWebhook, label: 'Webhook', detail: 'Incoming events' },
    ],
    link: {
      label: 'Forward incoming SMS to a webhook',
      to: '/blog/forward-incoming-sms-from-phone-to-webhook',
    },
  },
]
</script>

<template>
  <section
    id="integrations"
    class="hs-section hs-int"
    aria-labelledby="int-title"
  >
    <div class="hs-container hs-int-layout">
      <div class="hs-int-copy">
        <LandingSectionHeading
          eyebrow="Integrations & automation"
          heading-id="int-title"
          lead="Connect your workflows with thousands of apps through Zapier, or wire httpSMS straight into your own stack with the API and webhooks."
        >
          Connect Messaging With the
          <span class="hs-gradient-text">Tools You Already Use.</span>
        </LandingSectionHeading>
        <p v-reveal="80" class="hs-int-note">
          Zapier connects through its Webhooks step and the httpSMS HTTP API.
          There is no separate Zapier app to install.
        </p>
      </div>

      <ol class="hs-int-flows">
        <li
          v-for="(flow, index) in flows"
          :key="flow.id"
          v-reveal="index * 100"
          class="hs-int-flow hs-glass"
        >
          <div class="hs-int-flow-head">
            <h3>{{ flow.title }}</h3>
            <p>{{ flow.text }}</p>
          </div>
          <div
            class="hs-int-track"
            :style="{ '--steps': flow.steps.length }"
            aria-hidden="true"
          >
            <template v-for="(step, stepIndex) in flow.steps" :key="step.label">
              <span
                v-if="stepIndex > 0"
                class="hs-int-wire"
                :style="{ '--delay': `${stepIndex * 0.35}s` }"
                ><i
              /></span>
              <span class="hs-int-step">
                <span class="hs-int-step-icon">
                  <img
                    v-if="step.image"
                    :src="step.image"
                    alt=""
                    width="44"
                    height="12"
                  />
                  <LandingIcon v-else-if="step.icon" :path="step.icon" />
                </span>
                <strong>{{ step.label }}</strong>
                <small>{{ step.detail }}</small>
              </span>
            </template>
          </div>
          <NuxtLink :to="flow.link.to" class="hs-link hs-int-link">
            {{ flow.link.label }} <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </li>
      </ol>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-int-layout {
  display: grid;
  grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr);
  gap: clamp(40px, 5vw, 80px);
  align-items: start;
}

.hs-int-copy {
  position: sticky;
  top: calc(var(--hs-nav-h) + 40px);
}

.hs-int-note {
  margin: 24px 0 0;
  padding-left: 14px;
  border-left: 2px solid rgb(0 212 255 / 40%);
  color: var(--hs-dim);
  font-size: 14px;
  line-height: 1.6;
}

.hs-int-flows {
  display: grid;
  gap: 18px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.hs-int-flow {
  padding: 24px;
  border-radius: var(--hs-radius-lg);
  transition:
    border-color 0.3s ease,
    transform 0.5s var(--hs-ease);

  &:hover {
    border-color: rgb(0 212 255 / 30%);
    transform: translateX(4px);
  }
}

.hs-int-flow-head {
  h3 {
    margin: 0;
    font-family: var(--hs-font-display);
    font-size: 1.2rem;
    font-weight: 600;
  }

  p {
    margin: 6px 0 0;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }
}

.hs-int-track {
  display: flex;
  align-items: flex-start;
  margin-top: 22px;
}

.hs-int-step {
  display: flex;
  flex: none;
  flex-direction: column;
  gap: 4px;
  align-items: center;
  width: 92px;
  text-align: center;

  strong {
    margin-top: 6px;
    font-size: 13px;
    font-weight: 600;
  }

  small {
    color: var(--hs-dim);
    font-family: var(--hs-font-mono);
    font-size: 10.5px;
  }
}

.hs-int-step-icon {
  display: grid;
  place-items: center;
  width: 52px;
  height: 52px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 16px;
  background: linear-gradient(145deg, #15253f, #0b1528);
  color: var(--hs-cyan);

  svg {
    width: 24px;
    height: 24px;
  }

  img {
    width: 40px;
    height: auto;
  }
}

.hs-int-wire {
  position: relative;
  flex: 1;
  min-width: 18px;
  height: 2px;
  margin-top: 25px;
  overflow: hidden;
  background: rgb(154 170 192 / 18%);

  i {
    position: absolute;
    top: 0;
    left: -30%;
    width: 30%;
    height: 2px;
    background: linear-gradient(90deg, transparent, var(--hs-cyan));
    animation: hs-int-wire 2.4s var(--hs-ease) infinite;
    animation-delay: var(--delay, 0s);
  }
}

.hs-int-link {
  margin-top: 20px;
  font-size: 14px;
}

@keyframes hs-int-wire {
  to {
    left: 100%;
  }
}

@media (width <= 1145px) {
  .hs-int-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-int-copy {
    position: static;
  }
}

@media (width <= 600px) {
  .hs-int-flow {
    padding: 20px 16px;
  }

  .hs-int-step {
    width: 64px;

    small {
      display: none;
    }

    strong {
      font-size: 11.5px;
    }
  }

  .hs-int-step-icon {
    width: 44px;
    height: 44px;
    border-radius: 13px;

    img {
      width: 34px;
    }
  }

  .hs-int-wire {
    min-width: 8px;
    margin-top: 21px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-int-wire i {
    animation: none;
  }
}
</style>
