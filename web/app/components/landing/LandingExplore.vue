<script setup lang="ts">
import {
  mdiArrowRight,
  mdiViewGridPlusOutline,
  mdiCodeBraces,
  mdiSitemapOutline,
  mdiLightbulbOnOutline,
  mdiHelpCircleOutline,
  mdiCellphoneArrowDown,
} from '@mdi/js'

const appStore = useAppStore()

interface ExploreCard {
  path: string
  icon: string
  accent: string
  kicker: string
  title: string
  text: string
  cta: string
  links: { label: string; hash: string }[]
}

const cards: ExploreCard[] = [
  {
    path: '/features',
    icon: mdiViewGridPlusOutline,
    accent: '0 212 255',
    kicker: 'Features',
    title: 'Messaging features',
    text: 'Bulk campaigns, scheduling, sending limits, multiple phones and device monitoring, all managed from the dashboard.',
    cta: 'Explore features',
    links: [
      { label: 'Bulk SMS', hash: '#bulk-sms' },
      { label: 'Scheduling', hash: '#scheduling' },
      { label: 'Sending control', hash: '#rate-control' },
      { label: 'Multiple devices', hash: '#devices' },
      { label: 'Monitoring', hash: '#monitoring' },
    ],
  },
  {
    path: '/developers',
    icon: mdiCodeBraces,
    accent: '137 91 255',
    kicker: 'Developers',
    title: 'Developer hub',
    text: 'Code examples for JavaScript, Python, Go and cURL, a REST API for every resource, and webhooks that push events to your app as they happen.',
    cta: 'Open the developer hub',
    links: [
      { label: 'Code examples', hash: '#code-examples' },
      { label: 'REST API', hash: '#api' },
      { label: 'Webhooks', hash: '#webhooks' },
    ],
  },
  {
    path: '/platform',
    icon: mdiSitemapOutline,
    accent: '54 124 255',
    kicker: 'Platform',
    title: 'Platform & security',
    text: 'Follow a message through the system, see which layers are encrypted, and audit the open-source code yourself.',
    cta: 'See the platform',
    links: [
      { label: 'Architecture', hash: '#architecture' },
      { label: 'Privacy & encryption', hash: '#privacy' },
      { label: 'Open source', hash: '#open-source' },
    ],
  },
  {
    path: '/solutions',
    icon: mdiLightbulbOnOutline,
    accent: '46 230 166',
    kicker: 'Solutions',
    title: 'Solutions',
    text: 'Patterns for alerts, campaigns, two-way conversations and no-code automation with Zapier and Google Sheets.',
    cta: 'Browse solutions',
    links: [
      { label: 'Alerts', hash: '#alerts' },
      { label: 'Campaigns', hash: '#campaigns' },
      { label: 'Conversations', hash: '#conversations' },
      { label: 'Integrations', hash: '#integrations' },
    ],
  },
]
</script>

<template>
  <section
    id="explore"
    class="hs-section hs-explore"
    aria-labelledby="explore-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        eyebrow="Explore SigmaMsg"
        heading-id="explore-title"
        align="center"
        lead="Everything a messaging stack needs, running on hardware you already own. Pick where you want to start."
      >
        A complete messaging toolkit,
        <span class="hs-gradient-text">powered by one Android phone.</span>
      </LandingSectionHeading>

      <div class="hs-explore-grid">
        <article
          v-for="(card, index) in cards"
          :key="card.path"
          v-reveal="(index % 2) * 90"
          class="hs-explore-card"
          :style="{ '--accent': card.accent }"
        >
          <div class="hs-explore-head">
            <span class="hs-explore-icon"
              ><LandingIcon :path="card.icon"
            /></span>
            <span class="hs-explore-kicker hs-mono">
              {{ String(index + 1).padStart(2, '0') }} · {{ card.kicker }}
            </span>
          </div>

          <h3>
            <NuxtLink :to="card.path" class="hs-explore-title">
              {{ card.title }}
            </NuxtLink>
          </h3>
          <p>{{ card.text }}</p>

          <ul class="hs-explore-links" :aria-label="`${card.title} topics`">
            <li v-for="link in card.links" :key="link.hash">
              <NuxtLink :to="{ path: card.path, hash: link.hash }">
                {{ link.label }}
              </NuxtLink>
            </li>
          </ul>

          <NuxtLink
            :to="card.path"
            class="hs-explore-cta"
            :aria-label="`${card.cta}: ${card.title}`"
          >
            {{ card.cta }}
            <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </article>
      </div>

      <div v-reveal class="hs-explore-more">
        <NuxtLink to="/faq">
          <LandingIcon :path="mdiHelpCircleOutline" />
          <span><strong>FAQ</strong> Answers to common questions</span>
          <LandingIcon class="hs-explore-arrow" :path="mdiArrowRight" />
        </NuxtLink>
        <a :href="appStore.appData.appDownloadUrl" download>
          <LandingIcon :path="mdiCellphoneArrowDown" />
          <span><strong>Android app</strong> Download the gateway APK</span>
          <LandingIcon class="hs-explore-arrow" :path="mdiArrowRight" />
        </a>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-explore {
  background: radial-gradient(
    ellipse 70% 50% at 50% 0%,
    rgb(54 124 255 / 8%),
    transparent 70%
  );
}

.hs-explore-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  margin-top: clamp(40px, 5vw, 64px);
}

.hs-explore-card {
  position: relative;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: clamp(24px, 3vw, 36px);
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-xl);
  background:
    radial-gradient(
      circle at 100% 0%,
      rgb(var(--accent) / 14%),
      transparent 50%
    ),
    linear-gradient(180deg, var(--hs-card), rgb(12 20 36 / 70%));
  transition:
    border-color 0.3s ease,
    box-shadow 0.5s var(--hs-ease);

  &:hover,
  &:focus-within {
    border-color: rgb(var(--accent) / 40%);
    box-shadow: 0 40px 80px -50px rgb(var(--accent) / 55%);
  }

  h3 {
    margin: 22px 0 0;
    font-family: var(--hs-font-display);
    font-size: clamp(1.45rem, 1.2rem + 0.8vw, 1.9rem);
    font-weight: 600;
    letter-spacing: -0.025em;
  }

  > p {
    margin: 12px 0 0;
    color: var(--hs-muted);
    line-height: 1.65;
  }
}

.hs-explore-title {
  color: inherit;
  text-decoration: none;

  &:hover {
    color: rgb(var(--accent));
  }
}

.hs-explore-head {
  display: flex;
  gap: 14px;
  align-items: center;
}

.hs-explore-icon {
  display: grid;
  place-items: center;
  width: 52px;
  height: 52px;
  border: 1px solid rgb(var(--accent) / 35%);
  border-radius: 16px;
  background: rgb(var(--accent) / 10%);
  box-shadow: 0 0 30px rgb(var(--accent) / 20%);
  color: rgb(var(--accent));

  :deep(svg) {
    width: 24px;
    height: 24px;
  }
}

.hs-explore-kicker {
  color: rgb(var(--accent));
  font-size: 12px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-explore-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 22px 0 0;
  padding: 0;
  list-style: none;

  a {
    display: inline-block;
    padding: 7px 13px;
    border: 1px solid var(--hs-line);
    border-radius: 999px;
    background: rgb(7 11 20 / 45%);
    color: #d4ddec;
    font-size: 13.5px;
    text-decoration: none;
    transition:
      border-color 0.2s ease,
      color 0.2s ease;

    &:hover {
      border-color: rgb(var(--accent) / 45%);
      color: #fff;
    }
  }
}

.hs-explore-cta {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  align-self: flex-start;
  margin-top: auto;
  padding-top: 26px;
  color: rgb(var(--accent));
  font-weight: 600;
  text-decoration: none;

  :deep(svg) {
    width: 18px;
    height: 18px;
    transition: transform 0.3s var(--hs-ease);
  }

  &:hover :deep(svg) {
    transform: translateX(4px);
  }
}

.hs-explore-more {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  margin-top: 20px;

  a {
    display: flex;
    gap: 14px;
    align-items: center;
    padding: 18px 22px;
    border: 1px solid var(--hs-line);
    border-radius: var(--hs-radius-lg);
    background: rgb(16 28 48 / 45%);
    color: var(--hs-muted);
    font-size: 14.5px;
    text-decoration: none;
    transition: border-color 0.25s ease;

    &:hover {
      border-color: rgb(0 212 255 / 35%);
    }
  }

  strong {
    margin-right: 8px;
    color: var(--hs-text);
    font-weight: 600;
  }

  span {
    flex: 1;
  }

  :deep(svg) {
    flex: none;
    width: 22px;
    height: 22px;
    color: var(--hs-cyan);
  }
}

.hs-explore-arrow {
  opacity: 0.7;
}

@media (width <= 900px) {
  .hs-explore-grid,
  .hs-explore-more {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-explore-cta:hover :deep(svg) {
    transform: none;
  }
}
</style>
