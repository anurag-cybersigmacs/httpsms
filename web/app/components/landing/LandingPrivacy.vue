<script setup lang="ts">
import {
  mdiArrowRight,
  mdiLockOutline,
  mdiShieldLockOutline,
  mdiSignalCellular3,
  mdiKeyChange,
  mdiCellphoneKey,
  mdiDeleteClockOutline,
  mdiServerSecurity,
} from '@mdi/js'

const appStore = useAppStore()

const layers = [
  {
    id: 'transport',
    icon: mdiLockOutline,
    tag: 'Transport encryption',
    title: 'HTTPS between your app, the server and the phone',
    text: 'API requests, webhooks to HTTPS endpoints and the Android app all talk over TLS, so messages are protected while they travel across the internet.',
    status: 'Always on',
    tone: 'blue',
  },
  {
    id: 'e2e',
    icon: mdiShieldLockOutline,
    tag: 'End-to-end encryption',
    title: 'AES-256, with a key only you and your phone know',
    text: 'Encrypt the message content with your passphrase before calling the API. The server, its database and your webhooks only ever see ciphertext; the phone decrypts just before sending. Incoming texts are encrypted on the phone before upload.',
    status: 'Optional, per message',
    tone: 'cyan',
  },
  {
    id: 'carrier',
    icon: mdiSignalCellular3,
    tag: 'Carrier network',
    title: 'The last hop is a standard SMS',
    text: 'Between your SIM and the recipient, the text travels over the mobile network like any other SMS. That hop is not end-to-end encrypted by SigmaMsg or anyone else.',
    status: 'Not encrypted by SigmaMsg',
    tone: 'amber',
  },
]

const controls = [
  {
    icon: mdiServerSecurity,
    title: 'Storage you control',
    text: 'Without end-to-end encryption, message text is stored readable in the database. Self-hosting keeps that database on your own infrastructure.',
  },
  {
    icon: mdiKeyChange,
    title: 'API credential protection',
    text: 'Rotate your account API key from Settings at any time, and get an email whenever it changes.',
  },
  {
    icon: mdiCellphoneKey,
    title: 'Device-level isolation',
    text: 'Phone API keys sign devices in without sharing your account key, and can be revoked one by one.',
  },
  {
    icon: mdiDeleteClockOutline,
    title: 'Privacy controls',
    text: 'Delete individual messages or whole conversations from the dashboard or the API.',
  },
]
</script>

<template>
  <section
    id="privacy"
    class="hs-section hs-privacy"
    aria-labelledby="privacy-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="I · Privacy & encryption"
        heading-id="privacy-title"
        tone="violet"
        lead="Three layers protect a message on its way to the recipient. Here is exactly what each one covers, and what it does not."
      >
        Your Messages. Your Privacy.
        <span class="hs-gradient-text">Your Control.</span>
      </LandingSectionHeading>

      <ol class="hs-privacy-layers">
        <li
          v-for="(layer, index) in layers"
          :key="layer.id"
          v-reveal="index * 110"
          class="hs-privacy-layer"
          :class="`is-${layer.tone}`"
          :style="{ '--depth': index }"
        >
          <span class="hs-privacy-icon"
            ><LandingIcon :path="layer.icon"
          /></span>
          <div class="hs-privacy-body">
            <p class="hs-privacy-tag hs-mono">{{ layer.tag }}</p>
            <h3>{{ layer.title }}</h3>
            <p>{{ layer.text }}</p>
          </div>
          <span class="hs-privacy-status">{{ layer.status }}</span>
        </li>
      </ol>

      <div class="hs-privacy-bottom">
        <ul class="hs-privacy-controls">
          <li
            v-for="(control, index) in controls"
            :key="control.title"
            v-reveal="index * 60"
          >
            <LandingIcon :path="control.icon" />
            <strong>{{ control.title }}</strong>
            <span>{{ control.text }}</span>
          </li>
        </ul>
        <div v-reveal="120" class="hs-privacy-cta hs-glass">
          <p class="hs-mono">AES-256-CFB · SHA-256 key · new IV per message</p>
          <p>
            Set a passphrase in the Android app, then encrypt the content with
            the same passphrase and send it with encrypted set to true.
          </p>
          <a
            :href="appStore.appData.appDownloadUrl"
            class="hs-btn hs-btn-ghost hs-btn-sm"
            download
          >
            Get the Android app
            <LandingIcon class="hs-btn-arrow" :path="mdiArrowRight" />
          </a>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-privacy-layers {
  display: grid;
  gap: 14px;
  max-width: 1040px;
  margin: clamp(44px, 5vw, 72px) auto 0;
  padding: 0;
  list-style: none;
  perspective: 1400px;
}

.hs-privacy-layer {
  --tone: var(--hs-blue);
  --tone-soft: rgb(54 124 255 / 12%);

  position: relative;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 22px;
  align-items: center;
  margin-inline: calc(var(--depth) * 22px);
  padding: 24px 28px;
  border: 1px solid color-mix(in srgb, var(--tone) 35%, transparent);
  border-radius: var(--hs-radius-lg);
  background:
    linear-gradient(90deg, var(--tone-soft), transparent 60%),
    rgb(12 20 36 / 85%);
  box-shadow: 0 30px 60px -40px rgb(0 0 0 / 90%);
  transition: transform 0.5s var(--hs-ease);

  &:hover {
    transform: translateY(-3px) rotateX(3deg);
  }

  &.is-cyan {
    --tone: var(--hs-cyan);
    --tone-soft: rgb(0 212 255 / 12%);
  }

  &.is-amber {
    --tone: var(--hs-amber);
    --tone-soft: rgb(255 181 71 / 9%);
  }

  h3 {
    margin: 4px 0 0;
    font-family: var(--hs-font-display);
    font-size: 1.25rem;
    font-weight: 600;
    letter-spacing: -0.02em;
  }

  .hs-privacy-body > p:last-child {
    margin: 8px 0 0;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.65;
  }
}

.hs-privacy-icon {
  display: grid;
  place-items: center;
  width: 52px;
  height: 52px;
  border: 1px solid color-mix(in srgb, var(--tone) 45%, transparent);
  border-radius: 16px;
  background: var(--tone-soft);
  color: var(--tone);

  svg {
    width: 26px;
    height: 26px;
  }
}

.hs-privacy-tag {
  margin: 0;
  color: var(--tone);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-privacy-status {
  padding: 6px 12px;
  border: 1px solid color-mix(in srgb, var(--tone) 40%, transparent);
  border-radius: 999px;
  color: var(--tone);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.hs-privacy-bottom {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 0.6fr);
  gap: 32px;
  align-items: start;
  margin-top: 56px;
}

.hs-privacy-controls {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 28px 36px;
  margin: 0;
  padding: 0;
  list-style: none;

  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 4px 12px;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }

  svg {
    grid-row: span 2;
    width: 22px;
    height: 22px;
    margin-top: 1px;
    color: #b9a0ff;
  }

  strong {
    color: var(--hs-text);
    font-weight: 600;
  }
}

.hs-privacy-cta {
  padding: 24px;
  border-radius: var(--hs-radius-lg);

  p {
    margin: 0;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }

  .hs-mono {
    margin-bottom: 10px;
    color: var(--hs-cyan);
    font-size: 11.5px;
  }

  .hs-btn {
    margin-top: 18px;
  }
}

@media (width <= 1145px) {
  .hs-privacy-bottom {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width <= 840px) {
  .hs-privacy-layer {
    grid-template-columns: auto minmax(0, 1fr);
    margin-inline: 0;
    padding: 20px;
  }

  .hs-privacy-status {
    grid-column: 2;
    justify-self: start;
    white-space: normal;
  }
}

@media (width <= 600px) {
  .hs-privacy-layer {
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }

  .hs-privacy-status {
    grid-column: 1;
  }

  .hs-privacy-controls {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
