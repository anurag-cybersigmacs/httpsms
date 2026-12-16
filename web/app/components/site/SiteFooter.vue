<script setup lang="ts">
import { mdiDownload, mdiSourceBranch } from '@mdi/js'

const appStore = useAppStore()
const year = new Date().getFullYear()

interface FooterLink {
  label: string
  to?: string
  href?: string
}

const columns = computed<{ title: string; links: FooterLink[] }[]>(() => [
  {
    title: 'Product',
    links: [
      { label: 'Platform', to: '/platform' },
      { label: 'Features', to: '/features' },
      { label: 'Solutions', to: '/solutions' },
      { label: 'Bulk Messaging', to: '/features#bulk-sms' },
      { label: 'Integrations', to: '/solutions#integrations' },
    ],
  },
  {
    title: 'Developers',
    links: [
      { label: 'Developer Hub', to: '/developers' },
      { label: 'API Docs', to: '/docs' },
      { label: 'SDKs', to: '/docs#sdks' },
      { label: 'Code Examples', to: '/developers#code-examples' },
      { label: 'Webhooks', to: '/docs#webhooks' },
    ],
  },
  {
    title: 'Resources',
    links: [
      { label: 'FAQ', to: '/faq' },
      { label: 'Architecture', to: '/platform#architecture' },
      { label: 'Privacy & Encryption', to: '/platform#privacy' },
      { label: 'Source Code', href: appStore.appData.githubUrl },
    ],
  },
  {
    title: 'Legal',
    links: [
      { label: 'Terms & Conditions', to: '/terms-and-conditions' },
      { label: 'Privacy Policy', to: '/privacy-policy' },
    ],
  },
])
</script>

<template>
  <footer class="hs-footer">
    <div class="hs-footer-glow" aria-hidden="true" />
    <div class="hs-container">
      <div class="hs-footer-top">
        <div class="hs-footer-brand">
          <NuxtLink to="/" class="hs-footer-logo" aria-label="SigmaMsg home">
            <img src="/img/logo.svg" alt="" width="36" height="36" />
            <span>Sigma<em>Msg</em></span>
          </NuxtLink>
          <p>
            Turn Android phones into a programmable SMS gateway with a simple
            HTTP API, webhooks and a dashboard for your whole team.
          </p>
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
                <NuxtLink v-if="link.to" :to="link.to">
                  {{ link.label }}
                </NuxtLink>
                <a
                  v-else-if="link.href"
                  :href="link.href"
                  target="_blank"
                  rel="noopener"
                >
                  {{ link.label }}
                </a>
              </li>
            </ul>
          </div>
        </nav>
      </div>

      <div class="hs-footer-bottom">
        <p>© {{ year }} {{ appStore.appData.name }}</p>
        <p>
          Free software under the AGPL-3.0 licence ·
          <a
            :href="appStore.appData.githubUrl"
            class="hs-footer-source"
            target="_blank"
            rel="noopener"
          >
            <LandingIcon :path="mdiSourceBranch" /> Source code
          </a>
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

  em {
    background: linear-gradient(
      100deg,
      var(--hs-cyan),
      var(--hs-blue) 55%,
      var(--hs-violet)
    );
    background-clip: text;
    color: transparent;
    font-style: normal;
  }
}

.hs-footer-brand p {
  max-width: 320px;
  margin: 16px 0 0;
  color: var(--hs-muted);
  font-size: 14.5px;
  line-height: 1.65;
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
  grid-template-columns: repeat(4, minmax(0, 1fr));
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

.hs-footer-source {
  display: inline-flex;
  gap: 5px;
  align-items: center;
  color: var(--hs-muted);
  text-decoration: none;

  svg {
    width: 15px;
    height: 15px;
  }

  &:hover {
    color: var(--hs-text);
  }
}

@media (width <= 1145px) {
  .hs-footer-top {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-footer-columns {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (width <= 600px) {
  .hs-footer-columns {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
