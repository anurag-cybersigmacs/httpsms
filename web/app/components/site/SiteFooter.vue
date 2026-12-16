<script setup lang="ts">
import {
  mdiTwitter,
  mdiGithub,
  mdiHeart,
  mdiDownload,
  mdiCircle,
} from '@mdi/js'

const emit = defineEmits<{
  pricing: []
}>()

const appStore = useAppStore()
const year = new Date().getFullYear()

interface FooterLink {
  label: string
  hash?: string
  to?: string
  href?: string
  pricing?: boolean
  status?: boolean
}

const columns = computed<{ title: string; links: FooterLink[] }[]>(() => [
  {
    title: 'Product',
    links: [
      { label: 'Platform', hash: '#platform' },
      { label: 'Features', hash: '#features' },
      { label: 'Bulk Messaging', hash: '#bulk-sms' },
      { label: 'Integrations', hash: '#integrations' },
      ...(appStore.billingEnabled
        ? [
            { label: 'Pricing', pricing: true },
            {
              label: 'Affiliates',
              href: 'https://httpsms.lemonsqueezy.com/affiliates',
            },
          ]
        : []),
    ],
  },
  {
    title: 'Developers',
    links: [
      { label: 'Documentation', href: appStore.appData.documentationUrl },
      { label: 'API Reference', href: 'https://api.httpsms.com/index.html' },
      {
        label: 'Webhooks',
        href: 'https://docs.httpsms.com/webhooks/introduction',
      },
      { label: 'GitHub', href: appStore.appData.githubUrl },
      { label: 'Sandbox', href: 'https://sandbox.httpsms.com' },
    ],
  },
  {
    title: 'Resources',
    links: [
      { label: 'Blog', to: '/blog' },
      { label: 'Community', href: 'https://discord.gg/kGk8HVqeEZ' },
      {
        label: 'Site Status',
        href: 'https://status.httpsms.com',
        status: true,
      },
      { label: 'Request a Feature', href: 'https://httpsms.featurebase.app' },
    ],
  },
  {
    title: 'Legal',
    links: [
      { label: 'Terms & Conditions', to: '/terms-and-conditions' },
      { label: 'Privacy Policy', to: '/privacy-policy' },
    ],
  },
  {
    title: 'Support',
    links: [
      { label: 'Contact Support', href: 'mailto:support@httpsms.com' },
      { label: 'Discord', href: 'https://discord.gg/kGk8HVqeEZ' },
    ],
  },
])

function isExternal(href: string) {
  return /^https?:/.test(href)
}
</script>

<template>
  <footer class="hs-footer">
    <div class="hs-footer-glow" aria-hidden="true" />
    <div class="hs-container">
      <div class="hs-footer-top">
        <div class="hs-footer-brand">
          <NuxtLink to="/" class="hs-footer-logo" aria-label="httpSMS home">
            <img src="/img/logo.svg" alt="" width="36" height="36" />
            <span>httpSMS</span>
          </NuxtLink>
          <p>
            Turn Android phones into a programmable SMS gateway with a simple
            HTTP API, webhooks and a dashboard for your whole team.
          </p>
          <div class="hs-footer-social">
            <a
              href="https://twitter.com/httpsmsHQ"
              aria-label="httpSMS on Twitter"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiTwitter" />
            </a>
            <a
              :href="appStore.appData.githubUrl"
              aria-label="httpSMS on GitHub"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiGithub" />
            </a>
            <a
              href="https://discord.gg/kGk8HVqeEZ"
              aria-label="httpSMS on Discord"
              target="_blank"
              rel="noopener"
            >
              <img
                src="/img/discord-logo-blue.svg"
                alt=""
                width="20"
                height="20"
              />
            </a>
          </div>
          <a
            :href="appStore.appData.appDownloadUrl"
            class="hs-footer-download"
            download
          >
            <LandingIcon :path="mdiDownload" /> Download the Android app
          </a>
        </div>

        <nav class="hs-footer-columns" aria-label="Footer">
          <div v-for="column in columns" :key="column.title">
            <h2>{{ column.title }}</h2>
            <ul>
              <li v-for="link in column.links" :key="link.label">
                <NuxtLink v-if="link.hash" :to="{ path: '/', hash: link.hash }">
                  {{ link.label }}
                </NuxtLink>
                <NuxtLink v-else-if="link.to" :to="link.to">
                  {{ link.label }}
                </NuxtLink>
                <button
                  v-else-if="link.pricing"
                  type="button"
                  @click="emit('pricing')"
                >
                  {{ link.label }}
                </button>
                <a
                  v-else-if="link.href"
                  :href="link.href"
                  :target="isExternal(link.href) ? '_blank' : undefined"
                  :rel="isExternal(link.href) ? 'noopener' : undefined"
                >
                  {{ link.label }}
                  <LandingIcon
                    v-if="link.status"
                    class="hs-footer-status"
                    :path="mdiCircle"
                  />
                </a>
              </li>
            </ul>
          </div>
        </nav>
      </div>

      <div class="hs-footer-bottom">
        <p>© {{ year }} {{ appStore.appData.name }}</p>
        <p>
          Built on the open-source httpSMS project (AGPL-3.0), made with
          <LandingIcon class="hs-footer-heart" label="love" :path="mdiHeart" />
          in Tallinn.
        </p>
      </div>
    </div>
  </footer>
</template>

<style scoped lang="scss">
.hs-footer {
  position: relative;
  overflow: hidden;
  padding: clamp(56px, 7vw, 96px) 0 32px;
  border-top: 1px solid var(--hs-line);
  background: linear-gradient(180deg, #080d18, #05080f);
}

.hs-footer-glow {
  position: absolute;
  top: -200px;
  left: 50%;
  width: 900px;
  height: 400px;
  background: radial-gradient(ellipse, rgb(54 124 255 / 16%), transparent 65%);
  transform: translateX(-50%);
  pointer-events: none;
}

.hs-footer-top {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 2fr);
  gap: 48px;
}

.hs-footer-logo {
  display: inline-flex;
  gap: 10px;
  align-items: center;
  color: var(--hs-text);
  font-family: var(--hs-font-display);
  font-size: 22px;
  font-weight: 700;
  text-decoration: none;
}

.hs-footer-brand p {
  max-width: 320px;
  margin: 16px 0 0;
  color: var(--hs-muted);
  font-size: 14.5px;
  line-height: 1.65;
}

.hs-footer-social {
  display: flex;
  gap: 8px;
  margin-top: 22px;

  a {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border: 1px solid var(--hs-line-strong);
    border-radius: 12px;
    color: var(--hs-muted);
    transition:
      color 0.2s ease,
      border-color 0.2s ease;
  }

  a:hover {
    border-color: rgb(0 212 255 / 45%);
    color: var(--hs-text);
  }

  svg {
    width: 20px;
    height: 20px;
  }
}

.hs-footer-download {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  margin-top: 22px;
  color: var(--hs-cyan);
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;

  svg {
    width: 18px;
    height: 18px;
  }

  &:hover {
    text-decoration: underline;
    text-underline-offset: 4px;
  }
}

.hs-footer-columns {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 32px 24px;

  h2 {
    margin: 0 0 16px;
    color: var(--hs-text);
    font-family: var(--hs-font-mono);
    font-size: 12px;
    font-weight: 500;
    letter-spacing: 0.14em;
    text-transform: uppercase;
  }

  ul {
    display: grid;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  a,
  button {
    display: inline-flex;
    gap: 6px;
    align-items: center;
    padding: 0;
    border: 0;
    background: none;
    color: var(--hs-muted);
    font: inherit;
    font-size: 14.5px;
    text-align: left;
    text-decoration: none;
    cursor: pointer;
    transition: color 0.2s ease;
  }

  a:hover,
  button:hover {
    color: var(--hs-text);
  }
}

.hs-footer-status {
  width: 9px;
  height: 9px;
  color: var(--hs-green);
}

.hs-footer-bottom {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 24px;
  justify-content: space-between;
  margin-top: 56px;
  padding-top: 24px;
  border-top: 1px solid var(--hs-line);
  color: var(--hs-dim);
  font-size: 13px;

  p {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 5px;
    align-items: center;
    margin: 0;
  }
}

.hs-footer-heart {
  width: 15px;
  height: 15px;
  color: #ff5470;
}

@media (width <= 1145px) {
  .hs-footer-top {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-footer-columns {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (width <= 600px) {
  .hs-footer-columns {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
