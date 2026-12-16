<script setup lang="ts">
import {
  mdiSourceBranch,
  mdiScaleBalance,
  mdiLanguageGo,
  mdiAndroid,
  mdiVuejs,
} from '@mdi/js'

const appStore = useAppStore()

const stack = [
  { icon: mdiLanguageGo, path: 'api/', text: 'Go REST API and workers' },
  { icon: mdiAndroid, path: 'android/', text: 'Kotlin Android gateway app' },
  { icon: mdiVuejs, path: 'web/', text: 'Nuxt and Vuetify dashboard' },
]
</script>

<template>
  <section
    id="open-source"
    class="hs-section hs-oss"
    aria-labelledby="oss-title"
  >
    <div class="hs-container">
      <div class="hs-oss-panel">
        <div class="hs-oss-backdrop" aria-hidden="true">
          <LandingIcon :path="mdiSourceBranch" />
        </div>

        <div class="hs-oss-copy">
          <LandingSectionHeading
            eyebrow="H · Open source"
            heading-id="oss-title"
            lead="SigmaMsg is free software. You can read the source code, audit it before you trust it with your messages, and run every part of it on your own servers."
          >
            Transparent by Design.
            <span class="hs-gradient-text">Open by Nature.</span>
          </LandingSectionHeading>

          <div v-reveal="80" class="hs-oss-actions">
            <a
              :href="appStore.appData.githubUrl"
              class="hs-btn hs-btn-primary"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiSourceBranch" /> View the source code
            </a>
            <NuxtLink to="/platform#architecture" class="hs-btn hs-btn-ghost">
              How it is built
            </NuxtLink>
          </div>
        </div>

        <div class="hs-oss-side">
          <div v-reveal="100" class="hs-oss-card hs-glass">
            <div class="hs-oss-card-head">
              <span class="hs-mono">SigmaMsg source</span>
              <span class="hs-oss-license">
                <LandingIcon :path="mdiScaleBalance" /> AGPL-3.0
              </span>
            </div>
            <ul class="hs-oss-stack">
              <li v-for="item in stack" :key="item.path">
                <LandingIcon :path="item.icon" />
                <code>{{ item.path }}</code>
                <span>{{ item.text }}</span>
              </li>
            </ul>
          </div>

          <ol v-reveal="160" class="hs-oss-steps">
            <li>
              <strong>Review</strong>
              <span>Read the code, or audit it before you self-host.</span>
            </li>
            <li>
              <strong>Self-host</strong>
              <span
                >Run the API, the database and the dashboard on infrastructure
                you control.</span
              >
            </li>
            <li>
              <strong>Adapt</strong>
              <span
                >Change it to fit your needs. The AGPL-3.0 licence asks you to
                share your changes when you offer them as a service.</span
              >
            </li>
          </ol>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-oss-panel {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: clamp(32px, 5vw, 80px);
  padding: clamp(28px, 5vw, 72px);
  overflow: hidden;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-xl);
  background:
    radial-gradient(circle at 0% 100%, rgb(0 212 255 / 12%), transparent 45%),
    radial-gradient(circle at 100% 0%, rgb(137 91 255 / 16%), transparent 45%),
    var(--hs-bg-2);
}

.hs-oss-backdrop {
  position: absolute;
  bottom: -18%;
  left: -6%;
  width: 52%;
  color: rgb(255 255 255 / 3%);
  pointer-events: none;

  svg {
    width: 100%;
    height: auto;
  }
}

.hs-oss-copy {
  position: relative;
}

.hs-oss-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 32px;
}

.hs-oss-side {
  position: relative;
  display: grid;
  gap: 24px;
}

.hs-oss-card {
  padding: 22px;
  border-radius: var(--hs-radius-lg);
}

.hs-oss-card-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: center;
  justify-content: space-between;
  color: var(--hs-text);
  font-size: 13.5px;
}

.hs-oss-license {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 999px;
  color: var(--hs-muted);
  font-size: 12px;

  svg {
    width: 14px;
    height: 14px;
  }
}

.hs-oss-stack {
  display: grid;
  gap: 2px;
  margin: 18px 0 0;
  padding: 0;
  list-style: none;

  li {
    display: grid;
    grid-template-columns: auto 74px minmax(0, 1fr);
    gap: 10px;
    align-items: center;
    padding: 10px 2px;
    border-top: 1px solid rgb(154 170 192 / 8%);
    color: var(--hs-muted);
    font-size: 13.5px;
  }

  svg {
    width: 18px;
    height: 18px;
    color: var(--hs-cyan);
  }

  code {
    color: var(--hs-text);
    font-family: var(--hs-font-mono);
    font-size: 12.5px;
  }
}

.hs-oss-steps {
  display: grid;
  gap: 14px;
  margin: 0;
  padding: 0;
  list-style: none;
  counter-reset: oss;

  li {
    position: relative;
    display: grid;
    gap: 2px;
    padding-left: 46px;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.55;
    counter-increment: oss;
  }

  li::before {
    position: absolute;
    top: 0;
    left: 0;
    display: grid;
    place-items: center;
    width: 30px;
    height: 30px;
    border: 1px solid rgb(0 212 255 / 35%);
    border-radius: 9px;
    color: var(--hs-cyan);
    font-family: var(--hs-font-mono);
    font-size: 12px;
    content: counter(oss, decimal-leading-zero);
  }

  strong {
    color: var(--hs-text);
    font-weight: 600;
  }
}

@media (width <= 1145px) {
  .hs-oss-panel {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width <= 600px) {
  .hs-oss-stack li {
    grid-template-columns: auto minmax(0, 1fr);
  }

  .hs-oss-stack li span {
    grid-column: 2;
  }
}
</style>
