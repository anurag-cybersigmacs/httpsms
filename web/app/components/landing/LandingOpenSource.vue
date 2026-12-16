<script setup lang="ts">
import {
  mdiGithub,
  mdiArrowRight,
  mdiScaleBalance,
  mdiSourceFork,
  mdiStarOutline,
  mdiBookOpenPageVariantOutline,
  mdiForumOutline,
  mdiLanguageGo,
  mdiAndroid,
  mdiVuejs,
} from '@mdi/js'

const appStore = useAppStore()
const githubUrl = computed(() => appStore.appData.githubUrl.replace(/\/$/, ''))

// Live repository numbers from the public GitHub API. Nothing is shown when
// the request fails, so the page never displays made-up figures.
const stats = ref<{ stars: number; forks: number } | null>(null)

onMounted(async () => {
  const match = githubUrl.value.match(/github\.com\/([^/]+)\/([^/#?]+)/)
  if (!match) return
  const controller = new AbortController()
  const timeout = setTimeout(() => controller.abort(), 6000)
  try {
    const response = await fetch(
      `https://api.github.com/repos/${match[1]}/${match[2]}`,
      {
        headers: { Accept: 'application/vnd.github+json' },
        signal: controller.signal,
      },
    )
    if (!response.ok) return
    const data = await response.json()
    if (
      typeof data.stargazers_count === 'number' &&
      typeof data.forks_count === 'number'
    ) {
      stats.value = { stars: data.stargazers_count, forks: data.forks_count }
    }
  } catch {
    // Offline, rate limited or blocked: leave the stats hidden.
  } finally {
    clearTimeout(timeout)
  }
})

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
          <LandingIcon :path="mdiGithub" />
        </div>

        <div class="hs-oss-copy">
          <LandingSectionHeading
            eyebrow="H · Open-source ecosystem"
            heading-id="oss-title"
            lead="httpSMS is an open-source project. Explore the source code, review the implementation and contribute to the community. Every line that handles your messages is public."
          >
            Transparent by Design.
            <span class="hs-gradient-text">Open by Nature.</span>
          </LandingSectionHeading>

          <div v-reveal="80" class="hs-oss-actions">
            <a
              :href="githubUrl"
              class="hs-btn hs-btn-primary"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiGithub" /> View the repository
            </a>
            <a
              :href="appStore.appData.documentationUrl"
              class="hs-btn hs-btn-ghost"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiBookOpenPageVariantOutline" />
              Documentation
            </a>
          </div>
        </div>

        <div class="hs-oss-side">
          <div v-reveal="100" class="hs-oss-card hs-glass">
            <div class="hs-oss-card-head">
              <span class="hs-mono">{{
                githubUrl.replace('https://github.com/', '')
              }}</span>
              <span class="hs-oss-license">
                <LandingIcon :path="mdiScaleBalance" /> AGPL-3.0
              </span>
            </div>
            <dl v-if="stats" class="hs-oss-stats">
              <div>
                <dt><LandingIcon :path="mdiStarOutline" /> Stars</dt>
                <dd><LandingCounter :value="stats.stars" /></dd>
              </div>
              <div>
                <dt><LandingIcon :path="mdiSourceFork" /> Forks</dt>
                <dd><LandingCounter :value="stats.forks" /></dd>
              </div>
              <p class="hs-oss-live hs-mono">
                <i class="hs-dot" /> live from GitHub
              </p>
            </dl>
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
              <strong>Discuss</strong>
              <span
                ><a :href="`${githubUrl}/issues`" target="_blank" rel="noopener"
                  >Open an issue</a
                >
                or join the
                <a
                  href="https://discord.gg/kGk8HVqeEZ"
                  target="_blank"
                  rel="noopener"
                  >Discord community</a
                >.</span
              >
            </li>
            <li>
              <strong>Contribute</strong>
              <span
                >Fork, change and send a pull request. Please follow the
                <a
                  :href="`${githubUrl}/blob/HEAD/CODE_OF_CONDUCT.md`"
                  target="_blank"
                  rel="noopener"
                  >code of conduct</a
                >.</span
              >
            </li>
          </ol>
        </div>
      </div>
      <p v-reveal class="hs-oss-foot">
        <LandingIcon :path="mdiForumOutline" />
        Have an idea?
        <a
          href="https://httpsms.featurebase.app"
          class="hs-link"
          target="_blank"
          rel="noopener"
          >Request a feature <LandingIcon :path="mdiArrowRight"
        /></a>
      </p>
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

.hs-oss-stats {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin: 18px 0 0;

  > div {
    padding: 14px 16px;
    border: 1px solid var(--hs-line);
    border-radius: 14px;
    background: rgb(7 11 20 / 55%);
  }

  dt {
    display: flex;
    gap: 6px;
    align-items: center;
    color: var(--hs-muted);
    font-size: 12.5px;

    svg {
      width: 15px;
      height: 15px;
      color: var(--hs-amber);
    }
  }

  dd {
    margin: 4px 0 0;
    font-family: var(--hs-font-display);
    font-size: 2rem;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
}

.hs-oss-live {
  display: flex;
  grid-column: 1 / -1;
  gap: 8px;
  align-items: center;
  margin: 0;
  color: var(--hs-dim);
  font-size: 11px;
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

  a {
    color: var(--hs-cyan);
  }
}

.hs-oss-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  justify-content: center;
  margin: 28px 0 0;
  color: var(--hs-muted);

  > svg {
    width: 20px;
    height: 20px;
    color: var(--hs-violet);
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
