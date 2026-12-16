<script setup lang="ts">
import {
  mdiArrowRight,
  mdiBookOpenPageVariantOutline,
  mdiSourceBranch,
  mdiAndroid,
  mdiCodeBraces,
  mdiShieldLockOutline,
  mdiPlayCircleOutline,
  mdiCellphone,
  mdiApi,
  mdiServerNetwork,
  mdiAccountCircleOutline,
  mdiClose,
} from '@mdi/js'

const appStore = useAppStore()
const showVideo = ref(false)

const indicators = [
  { icon: mdiSourceBranch, label: 'Open Source' },
  { icon: mdiAndroid, label: 'Android Powered' },
  { icon: mdiCodeBraces, label: 'Developer Friendly' },
  { icon: mdiShieldLockOutline, label: 'Secure Communication' },
]

const flow = [
  { icon: mdiCellphone, title: 'Android Device', detail: 'Your SIM card' },
  { icon: mdiApi, title: 'Secure API', detail: 'HTTPS · API keys' },
  {
    icon: mdiServerNetwork,
    title: 'Messaging Infrastructure',
    detail: 'Queue · Webhooks',
  },
  {
    icon: mdiAccountCircleOutline,
    title: 'Recipient',
    detail: 'Standard SMS',
  },
]
</script>

<template>
  <section id="platform" class="hs-hero hs-anchor" aria-labelledby="hero-title">
    <div class="hs-hero-backdrop" aria-hidden="true">
      <div class="hs-hero-grid" />
      <div class="hs-hero-glow is-blue" />
      <div class="hs-hero-glow is-violet" />
      <div class="hs-hero-glow is-cyan" />
    </div>

    <div class="hs-container hs-hero-layout">
      <div class="hs-hero-copy">
        <p class="hs-eyebrow hs-hero-eyebrow">
          <span class="hs-dot" />
          Open-source Android SMS gateway
        </p>
        <h1 id="hero-title" class="hs-hero-title">
          <span>Your Phone.</span>
          <span>Your Network.</span>
          <span class="hs-gradient-text">Your SMS Infrastructure.</span>
        </h1>
        <p class="hs-hero-lead">
          Transform Android devices into powerful, programmable SMS gateways.
          Send, receive, automate and manage messages through secure APIs and
          intelligent messaging infrastructure.
        </p>
        <p class="hs-hero-support">
          Connect your Android devices to your applications and workflows. Build
          your own messaging infrastructure without depending entirely on
          expensive traditional SMS gateway services.
        </p>

        <div class="hs-hero-actions">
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
            Explore Documentation
          </a>
        </div>

        <button type="button" class="hs-hero-video" @click="showVideo = true">
          <LandingIcon :path="mdiPlayCircleOutline" />
          Watch the product demo
        </button>

        <ul class="hs-hero-indicators" aria-label="Highlights">
          <li v-for="item in indicators" :key="item.label">
            <LandingIcon :path="item.icon" />
            {{ item.label }}
          </li>
        </ul>
      </div>

      <div class="hs-hero-visual">
        <LandingHeroScene />
      </div>
    </div>

    <div class="hs-container">
      <ol class="hs-hero-flow" aria-label="How a message travels">
        <li
          v-for="(step, index) in flow"
          :key="step.title"
          v-reveal="150 + index * 90"
        >
          <span class="hs-hero-flow-icon">
            <LandingIcon :path="step.icon" />
          </span>
          <span>
            <strong>{{ step.title }}</strong>
            <small>{{ step.detail }}</small>
          </span>
        </li>
      </ol>
    </div>

    <v-dialog v-model="showVideo" max-width="960">
      <div class="hs-video-dialog">
        <button
          type="button"
          class="hs-video-close"
          aria-label="Close video"
          @click="showVideo = false"
        >
          <LandingIcon :path="mdiClose" />
        </button>
        <iframe
          v-if="showVideo"
          src="https://www.youtube-nocookie.com/embed/XTj17RA5txQ?rel=0&modestbranding=1&autoplay=1"
          title="httpSMS demo video"
          allow="
            accelerometer;
            autoplay;
            clipboard-write;
            encrypted-media;
            gyroscope;
            picture-in-picture;
            web-share;
          "
          allowfullscreen
        />
      </div>
    </v-dialog>
  </section>
</template>

<style scoped lang="scss">
.hs-hero {
  position: relative;
  overflow: hidden;
  padding: calc(var(--hs-nav-h) + clamp(28px, 5vw, 64px)) 0
    clamp(56px, 7vw, 96px);
  isolation: isolate;
}

.hs-hero-backdrop {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
}

.hs-hero-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgb(154 170 192 / 6%) 1px, transparent 1px),
    linear-gradient(90deg, rgb(154 170 192 / 6%) 1px, transparent 1px);
  background-repeat: repeat;
  background-size: 64px 64px;
  mask-image: radial-gradient(
    ellipse 80% 70% at 60% 40%,
    #000 30%,
    transparent 80%
  );
}

.hs-hero-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.55;

  &.is-blue {
    top: -10%;
    right: 8%;
    width: 620px;
    height: 620px;
    background: radial-gradient(circle, rgb(54 124 255 / 55%), transparent 65%);
  }

  &.is-violet {
    right: -12%;
    bottom: 0;
    width: 520px;
    height: 520px;
    background: radial-gradient(circle, rgb(137 91 255 / 45%), transparent 65%);
  }

  &.is-cyan {
    top: 30%;
    left: -14%;
    width: 480px;
    height: 480px;
    background: radial-gradient(circle, rgb(0 212 255 / 22%), transparent 65%);
  }
}

.hs-hero-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.08fr);
  gap: clamp(24px, 4vw, 56px);
  align-items: center;
  min-height: min(760px, calc(100svh - var(--hs-nav-h) - 120px));
}

.hs-hero-copy {
  position: relative;
  z-index: 1;
  animation: hs-hero-in 1s var(--hs-ease) both;
}

.hs-hero-title {
  display: flex;
  flex-direction: column;
  margin: 0;
  font-family: var(--hs-font-display);
  font-size: clamp(2.6rem, 1.1rem + 3.7vw, 4.75rem);
  font-weight: 600;
  line-height: 0.98;
  letter-spacing: -0.045em;

  span {
    display: block;
  }
}

.hs-hero-lead {
  max-width: 560px;
  margin: 28px 0 0;
  color: #dbe4f3;
  font-size: clamp(1.08rem, 1rem + 0.35vw, 1.26rem);
  line-height: 1.6;
}

.hs-hero-support {
  max-width: 540px;
  margin: 16px 0 0;
  color: var(--hs-muted);
  font-size: 1rem;
  line-height: 1.7;
}

.hs-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 36px;
}

.hs-hero-video {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 22px;
  padding: 6px 0;
  border: 0;
  background: none;
  color: var(--hs-muted);
  font: inherit;
  font-size: 14.5px;
  font-weight: 500;
  cursor: pointer;
  transition: color 0.25s ease;

  svg {
    width: 22px;
    height: 22px;
    color: var(--hs-cyan);
  }

  &:hover {
    color: var(--hs-text);
  }
}

.hs-hero-indicators {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 22px;
  margin: 30px 0 0;
  padding: 26px 0 0;
  border-top: 1px solid var(--hs-line);
  list-style: none;

  li {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: #c7d2e3;
    font-size: 14px;
    font-weight: 500;
  }

  svg {
    width: 18px;
    height: 18px;
    color: var(--hs-cyan);
  }
}

.hs-hero-visual {
  position: relative;
  height: clamp(440px, 40vw, 580px);
  margin-right: calc(-1 * clamp(0px, 3vw, 48px));
}

.hs-hero-flow {
  position: relative;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin: clamp(20px, 3vw, 36px) 0 0;
  padding: 0;
  list-style: none;
  counter-reset: flow;

  li {
    position: relative;
    display: flex;
    gap: 14px;
    align-items: center;
    padding: 16px 18px;
    border: 1px solid var(--hs-line);
    border-radius: var(--hs-radius);
    background: rgb(12 20 36 / 60%);
    backdrop-filter: blur(12px);
  }

  li:not(:last-child)::after {
    position: absolute;
    top: 50%;
    right: -14px;
    width: 14px;
    height: 2px;
    background: linear-gradient(90deg, var(--hs-cyan), var(--hs-violet));
    content: '';
  }

  strong {
    display: block;
    font-size: 14.5px;
    font-weight: 600;
  }

  small {
    display: block;
    margin-top: 2px;
    color: var(--hs-muted);
    font-family: var(--hs-font-mono);
    font-size: 11.5px;
  }
}

.hs-hero-flow-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 40px;
  height: 40px;
  border: 1px solid rgb(0 212 255 / 30%);
  border-radius: 12px;
  background: linear-gradient(
    145deg,
    rgb(0 212 255 / 16%),
    rgb(137 91 255 / 10%)
  );
  color: var(--hs-cyan);

  svg {
    width: 20px;
    height: 20px;
  }
}

.hs-video-dialog {
  position: relative;
  overflow: hidden;
  aspect-ratio: 16 / 9;
  border: 1px solid var(--hs-line-strong, rgb(154 170 192 / 24%));
  border-radius: 18px;
  background: #000;

  iframe {
    width: 100%;
    height: 100%;
    border: 0;
  }
}

.hs-video-close {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 1;
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border: 0;
  border-radius: 50%;
  background: rgb(0 0 0 / 60%);
  color: #fff;
  cursor: pointer;

  svg {
    width: 20px;
    height: 20px;
  }
}

@keyframes hs-hero-in {
  from {
    opacity: 0;
    transform: translate3d(0, 24px, 0);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

@media (width <= 1145px) {
  .hs-hero-layout {
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
  }

  .hs-hero-copy {
    max-width: 720px;
  }

  .hs-hero-visual {
    height: clamp(420px, 70vw, 600px);
    margin: 0;
  }

  .hs-hero-flow {
    grid-template-columns: repeat(2, minmax(0, 1fr));

    li:nth-child(2)::after {
      display: none;
    }
  }
}

@media (width <= 600px) {
  .hs-hero-title {
    font-size: clamp(2.35rem, 1.2rem + 7vw, 3rem);
  }

  .hs-hero-actions .hs-btn {
    flex: 1 1 100%;
  }

  .hs-hero-visual {
    height: 420px;
    margin-inline: -18px;
  }

  .hs-hero-flow {
    grid-template-columns: minmax(0, 1fr);

    li::after {
      display: none;
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-hero-copy {
    animation: none;
  }
}
</style>
