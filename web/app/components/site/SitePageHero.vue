<script setup lang="ts">
import { mdiChevronRight } from '@mdi/js'

export interface PageHeroLink {
  id: string
  label: string
}

withDefaults(
  defineProps<{
    crumb: string
    eyebrow?: string
    lead?: string
    links?: PageHeroLink[]
    headingId?: string
    icon?: string
  }>(),
  {
    eyebrow: '',
    lead: '',
    links: () => [],
    headingId: 'page-title',
    icon: '',
  },
)
</script>

<template>
  <section class="hs-page-hero" :aria-labelledby="headingId">
    <div class="hs-page-hero-backdrop" aria-hidden="true">
      <div class="hs-page-hero-grid" />
      <div class="hs-page-hero-glow is-cyan" />
      <div class="hs-page-hero-glow is-violet" />
      <div v-if="icon" class="hs-page-orbit">
        <span class="hs-page-ring is-1" />
        <span class="hs-page-ring is-2" />
        <span class="hs-page-ring is-3" />
        <span class="hs-page-orbit-dot is-a" />
        <span class="hs-page-orbit-dot is-b" />
        <span class="hs-page-orbit-core"><LandingIcon :path="icon" /></span>
      </div>
    </div>

    <div class="hs-container">
      <nav class="hs-crumbs" aria-label="Breadcrumb">
        <ol>
          <li><NuxtLink to="/">Home</NuxtLink></li>
          <li aria-current="page">
            <LandingIcon :path="mdiChevronRight" />
            {{ crumb }}
          </li>
        </ol>
      </nav>

      <div v-reveal class="hs-page-hero-copy">
        <p v-if="eyebrow" class="hs-eyebrow">{{ eyebrow }}</p>
        <h1 :id="headingId" class="hs-page-title">
          <slot />
        </h1>
        <p v-if="lead" class="hs-lead">{{ lead }}</p>
        <slot name="after" />
      </div>

      <nav
        v-if="links.length"
        v-reveal="120"
        class="hs-page-index"
        aria-label="On this page"
      >
        <span class="hs-page-index-label">On this page</span>
        <NuxtLink
          v-for="(link, index) in links"
          :key="link.id"
          :to="{ hash: `#${link.id}` }"
          class="hs-page-chip"
        >
          <span class="hs-mono">{{ String(index + 1).padStart(2, '0') }}</span>
          {{ link.label }}
        </NuxtLink>
      </nav>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-page-hero {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  padding: clamp(40px, 6vw, 84px) 0 clamp(24px, 4vw, 48px);
}

.hs-page-hero-backdrop {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
}

.hs-page-hero-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgb(154 170 192 / 6%) 1px, transparent 1px),
    linear-gradient(90deg, rgb(154 170 192 / 6%) 1px, transparent 1px);
  background-repeat: repeat;
  background-size: 64px 64px;
  mask-image: radial-gradient(
    ellipse 70% 90% at 30% 0%,
    #000 20%,
    transparent 75%
  );
}

.hs-page-hero-glow {
  position: absolute;
  width: 520px;
  height: 520px;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.5;

  &.is-cyan {
    top: -260px;
    left: -120px;
    background: rgb(0 212 255 / 30%);
  }

  &.is-violet {
    top: -200px;
    right: -160px;
    background: rgb(137 91 255 / 30%);
  }
}

.hs-crumbs {
  margin-bottom: clamp(28px, 4vw, 44px);

  ol {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    margin: 0;
    padding: 0;
    list-style: none;
    color: var(--hs-dim);
    font-size: 13.5px;
  }

  li {
    display: inline-flex;
    gap: 6px;
    align-items: center;
  }

  li[aria-current='page'] {
    color: var(--hs-muted);
  }

  a {
    color: var(--hs-muted);
    text-decoration: none;
    transition: color 0.2s ease;

    &:hover {
      color: var(--hs-text);
    }
  }

  :deep(svg) {
    width: 16px;
    height: 16px;
    opacity: 0.6;
  }
}

.hs-page-hero-copy {
  max-width: 760px;
}

.hs-page-title {
  margin: 0;
  font-family: var(--hs-font-display);
  font-size: clamp(2.4rem, 1.2rem + 3.4vw, 4.4rem);
  font-weight: 600;
  line-height: 1.02;
  letter-spacing: -0.04em;
  text-wrap: balance;
}

.hs-page-index {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  margin-top: clamp(32px, 4vw, 48px);
}

.hs-page-index-label {
  margin-right: 6px;
  color: var(--hs-dim);
  font-family: var(--hs-font-mono);
  font-size: 11.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-page-chip {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border: 1px solid var(--hs-line);
  border-radius: 999px;
  background: rgb(16 28 48 / 50%);
  color: #d4ddec;
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition:
    border-color 0.25s ease,
    background-color 0.25s ease,
    transform 0.35s var(--hs-ease);

  span {
    color: var(--hs-cyan);
    font-size: 11.5px;
  }

  &:hover {
    border-color: rgb(0 212 255 / 40%);
    background: rgb(0 212 255 / 7%);
    transform: translateY(-2px);
  }
}

/* Decorative rings on the right of the header, desktop only. */
.hs-page-orbit {
  position: absolute;
  top: 50%;
  right: max(24px, calc((100% - 1240px) / 2));
  width: 380px;
  height: 380px;
  transform: translateY(-46%);
}

.hs-page-ring {
  position: absolute;
  inset: 0;
  border: 1px solid rgb(0 212 255 / 18%);
  border-radius: 50%;

  &.is-2 {
    inset: 60px;
    border-color: rgb(137 91 255 / 24%);
    border-style: dashed;
    animation: hs-spin 40s linear infinite;
  }

  &.is-3 {
    inset: 120px;
    border-color: rgb(54 124 255 / 30%);
  }
}

.hs-page-orbit-dot {
  position: absolute;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--hs-cyan);
  box-shadow: 0 0 18px var(--hs-cyan);

  &.is-a {
    top: 52px;
    left: 52px;
  }

  &.is-b {
    right: 64px;
    bottom: 40px;
    background: var(--hs-violet);
    box-shadow: 0 0 18px var(--hs-violet);
  }
}

.hs-page-orbit-core {
  position: absolute;
  top: calc(50% - 48px);
  left: calc(50% - 48px);
  display: grid;
  place-items: center;
  width: 96px;
  height: 96px;
  border: 1px solid rgb(0 212 255 / 45%);
  border-radius: 28px;
  background: radial-gradient(circle at 30% 20%, #16406a, #0a1426);
  box-shadow:
    0 0 0 10px rgb(7 11 20 / 60%),
    0 0 60px rgb(0 212 255 / 35%);
  color: var(--hs-cyan);
  animation: hs-float 7s ease-in-out infinite;

  :deep(svg) {
    width: 42px;
    height: 42px;
  }
}

@media (width <= 1145px) {
  .hs-page-orbit {
    display: none;
  }
}

@media (width <= 600px) {
  .hs-page-index-label {
    flex-basis: 100%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-page-chip {
    transition: none;
  }

  .hs-page-ring.is-2,
  .hs-page-orbit-core {
    animation: none;
  }

  .hs-page-chip:hover {
    transform: none;
  }
}
</style>
