<script setup lang="ts">
import type { NuxtError } from '#app'
import { mdiArrowRight, mdiCodeBraces, mdiRefresh } from '@mdi/js'

const props = defineProps<{ error: NuxtError }>()

const appStore = useAppStore()

const status = computed(
  () => props.error.status ?? props.error.statusCode ?? 500,
)
const notFound = computed(() => status.value === 404)
const heading = computed(() =>
  notFound.value ? 'Page not found' : 'Something went wrong',
)

useHead({
  title: () => `${heading.value} - ${appStore.appData.name}`,
  meta: [{ name: 'robots', content: 'noindex' }],
})

function goTo(path: string) {
  clearError({ redirect: path })
}
</script>

<template>
  <NuxtLayout name="website">
    <section class="hs-error" aria-labelledby="error-title">
      <div class="hs-error-backdrop" aria-hidden="true">
        <div class="hs-error-grid" />
        <div class="hs-error-glow" />
      </div>
      <div class="hs-container hs-error-inner">
        <p class="hs-error-code" aria-hidden="true">{{ status }}</p>
        <h1 id="error-title" class="hs-error-title">{{ heading }}</h1>
        <p class="hs-lead">
          <template v-if="notFound">
            The page you are looking for does not exist or has moved.
          </template>
          <template v-else>
            An unexpected error stopped this page from loading. Please try again
            in a moment.
          </template>
        </p>
        <div class="hs-error-actions">
          <button
            type="button"
            class="hs-btn hs-btn-primary"
            @click="goTo('/')"
          >
            Back to home
            <LandingIcon class="hs-btn-arrow" :path="mdiArrowRight" />
          </button>
          <button
            v-if="notFound"
            type="button"
            class="hs-btn hs-btn-ghost"
            @click="goTo('/developers')"
          >
            <LandingIcon :path="mdiCodeBraces" /> Developer hub
          </button>
          <button
            v-else
            type="button"
            class="hs-btn hs-btn-ghost"
            @click="goTo($route.fullPath)"
          >
            <LandingIcon :path="mdiRefresh" /> Try again
          </button>
        </div>
      </div>
    </section>
  </NuxtLayout>
</template>

<style scoped lang="scss">
.hs-error {
  position: relative;
  display: grid;
  place-items: center;
  min-height: calc(100vh - var(--hs-nav-h) - 120px);
  padding: clamp(64px, 10vw, 140px) 0;
  overflow: hidden;
  text-align: center;
  isolation: isolate;
}

.hs-error-backdrop {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
}

.hs-error-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgb(154 170 192 / 6%) 1px, transparent 1px),
    linear-gradient(90deg, rgb(154 170 192 / 6%) 1px, transparent 1px);
  background-repeat: repeat;
  background-size: 56px 56px;
  mask-image: radial-gradient(ellipse 60% 55% at 50% 45%, #000, transparent);
}

.hs-error-glow {
  position: absolute;
  top: 18%;
  left: 50%;
  width: min(720px, 90vw);
  height: 360px;
  background: radial-gradient(
    ellipse,
    rgb(54 124 255 / 22%),
    rgb(137 91 255 / 10%) 45%,
    transparent 70%
  );
  transform: translateX(-50%);
}

.hs-error-inner {
  display: grid;
  justify-items: center;
}

.hs-error-code {
  margin: 0;
  background: linear-gradient(
    100deg,
    var(--hs-cyan),
    var(--hs-blue) 55%,
    var(--hs-violet)
  );
  background-clip: text;
  color: transparent;
  font-family: var(--hs-font-display);
  font-size: clamp(6rem, 18vw, 11rem);
  font-weight: 700;
  letter-spacing: -0.05em;
  line-height: 1;
}

.hs-error-title {
  margin: 12px 0 0;
  color: var(--hs-text);
  font-family: var(--hs-font-display);
  font-size: clamp(1.9rem, 4vw, 2.8rem);
  font-weight: 700;
  letter-spacing: -0.02em;
}

.hs-error-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  justify-content: center;
  margin-top: 36px;
}
</style>
