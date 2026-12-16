<script setup lang="ts">
import {
  mdiArrowRight,
  mdiBookOpenPageVariantOutline,
  mdiGithub,
} from '@mdi/js'

const appStore = useAppStore()
</script>

<template>
  <section class="hs-final" aria-labelledby="final-title">
    <div class="hs-container">
      <div v-reveal class="hs-final-panel">
        <div class="hs-final-network" aria-hidden="true">
          <svg viewBox="0 0 800 400" preserveAspectRatio="xMidYMid slice">
            <defs>
              <radialGradient id="hs-final-node">
                <stop offset="0" stop-color="#00d4ff" />
                <stop offset="1" stop-color="#00d4ff" stop-opacity="0" />
              </radialGradient>
            </defs>
            <g class="hs-final-links">
              <path d="M560 200 C470 120 380 90 260 70" />
              <path d="M560 200 C460 210 360 250 220 300" />
              <path d="M560 200 C640 110 700 80 780 60" />
              <path d="M560 200 C660 250 720 300 790 350" />
              <path d="M560 200 C500 300 440 360 360 390" />
            </g>
            <g class="hs-final-nodes">
              <circle cx="260" cy="70" r="16" />
              <circle cx="220" cy="300" r="12" />
              <circle cx="780" cy="60" r="14" />
              <circle cx="790" cy="350" r="12" />
              <circle cx="360" cy="390" r="10" />
            </g>
          </svg>
        </div>
        <div class="hs-final-glow" aria-hidden="true" />

        <div class="hs-final-copy">
          <p class="hs-eyebrow"><span class="hs-dot" /> Free and open source</p>
          <h2 id="final-title" class="hs-final-title">
            Your Android Device Is
            <span class="hs-gradient-text">More Powerful Than You Think.</span>
          </h2>
          <p class="hs-lead">
            Start building your own programmable SMS infrastructure with
            httpSMS.
          </p>
          <div class="hs-final-actions">
            <NuxtLink to="/login" class="hs-btn hs-btn-primary">
              Get Started Free
              <LandingIcon class="hs-btn-arrow" :path="mdiArrowRight" />
            </NuxtLink>
            <a
              :href="appStore.appData.documentationUrl"
              class="hs-btn hs-btn-ghost"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiBookOpenPageVariantOutline" />
              View Documentation
            </a>
            <a
              :href="appStore.appData.githubUrl"
              class="hs-btn hs-btn-ghost"
              target="_blank"
              rel="noopener"
            >
              <LandingIcon :path="mdiGithub" /> Explore GitHub
            </a>
          </div>
        </div>

        <div class="hs-final-phone">
          <LandingPhoneArt :tilt="-24" />
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-final {
  padding: clamp(40px, 6vw, 80px) 0 clamp(84px, 10vw, 140px);
}

.hs-final-panel {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(0, 0.75fr);
  gap: 24px;
  align-items: center;
  min-height: 520px;
  padding: clamp(32px, 6vw, 80px);
  overflow: hidden;
  border: 1px solid rgb(0 212 255 / 22%);
  border-radius: var(--hs-radius-xl);
  background:
    radial-gradient(
      ellipse 70% 90% at 85% 50%,
      rgb(54 124 255 / 30%),
      transparent 60%
    ),
    radial-gradient(
      ellipse 50% 60% at 0% 100%,
      rgb(137 91 255 / 22%),
      transparent 60%
    ),
    linear-gradient(135deg, #0d1a33, #070b14 70%);
  box-shadow:
    0 80px 160px -80px rgb(0 212 255 / 45%),
    inset 0 1px 0 rgb(255 255 255 / 8%);
  isolation: isolate;
}

.hs-final-network {
  position: absolute;
  inset: 0;
  z-index: -1;
  opacity: 0.8;

  svg {
    width: 100%;
    height: 100%;
  }
}

.hs-final-links path {
  fill: none;
  stroke: rgb(0 212 255 / 35%);
  stroke-dasharray: 4 10;
  stroke-width: 1.5;
  animation: hs-dash 9s linear infinite;
}

.hs-final-nodes circle {
  fill: url('#hs-final-node');
  opacity: 0.7;
}

.hs-final-glow {
  position: absolute;
  top: 50%;
  right: 8%;
  z-index: -1;
  width: 420px;
  height: 420px;
  border-radius: 50%;
  background: radial-gradient(circle, rgb(0 212 255 / 30%), transparent 65%);
  filter: blur(40px);
  transform: translateY(-50%);
}

.hs-final-title {
  margin: 0;
  font-family: var(--hs-font-display);
  font-size: clamp(2.2rem, 1.2rem + 3.6vw, 4.2rem);
  font-weight: 600;
  line-height: 1.02;
  letter-spacing: -0.04em;
  text-wrap: balance;
}

.hs-final-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 36px;
}

.hs-final-phone {
  display: grid;
  place-items: center;
  height: 100%;
  min-height: 380px;
}

@media (width <= 1145px) {
  .hs-final-panel {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-final-phone {
    min-height: 0;
    order: -1;
    height: 340px;
  }
}

@media (width <= 600px) {
  .hs-final-actions .hs-btn {
    flex: 1 1 100%;
  }

  .hs-final-phone {
    height: 300px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-final-links path {
    animation: none;
  }
}
</style>
