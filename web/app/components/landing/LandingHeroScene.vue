<script setup lang="ts">
import type { HeroScene, HeroNodeId } from '~/lib/heroScene'

// Loads three.js on demand and renders the interactive hero scene. Shows the
// CSS phone while loading, or permanently when WebGL is not available.
const container = ref<HTMLElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const labelRefs: Record<HeroNodeId, Ref<HTMLElement | null>> = {
  api: ref(null),
  platform: ref(null),
  recipient: ref(null),
}
const state = ref<'loading' | 'ready' | 'fallback'>('loading')

let scene: HeroScene | null = null
let observer: IntersectionObserver | null = null
let disposed = false

onMounted(async () => {
  if (!container.value || !canvas.value) return
  const reducedMotion = window.matchMedia(
    '(prefers-reduced-motion: reduce)',
  ).matches
  const compact = window.innerWidth < 840

  try {
    const { createHeroScene } = await import('~/lib/heroScene')
    if (disposed) return
    scene = createHeroScene({
      canvas: canvas.value,
      container: container.value,
      labels: {
        api: labelRefs.api.value,
        platform: labelRefs.platform.value,
        recipient: labelRefs.recipient.value,
      },
      reducedMotion,
      compact,
    })
    state.value = 'ready'
    observer = new IntersectionObserver(
      ([entry]) => scene?.setActive(Boolean(entry?.isIntersecting)),
      { threshold: 0.05 },
    )
    observer.observe(container.value)
  } catch (error) {
    console.warn('[hero] 3D scene unavailable, showing fallback', error)
    state.value = 'fallback'
  }
})

onBeforeUnmount(() => {
  disposed = true
  observer?.disconnect()
  scene?.dispose()
  scene = null
})
</script>

<template>
  <div ref="container" class="hs-scene" :class="`is-${state}`">
    <canvas ref="canvas" class="hs-scene-canvas" aria-hidden="true" />
    <div class="hs-scene-labels" aria-hidden="true">
      <span :ref="labelRefs.api" class="hs-scene-label">
        <i class="is-cyan" />Secure API
        <small>HTTPS · API keys</small>
      </span>
      <span :ref="labelRefs.platform" class="hs-scene-label">
        <i class="is-blue" />Messaging platform
        <small>Queue · Webhooks</small>
      </span>
      <span :ref="labelRefs.recipient" class="hs-scene-label">
        <i class="is-violet" />Recipient
        <small>SMS via your SIM</small>
      </span>
    </div>
    <div v-if="state !== 'ready'" class="hs-scene-fallback">
      <LandingPhoneArt :tilt="-20" />
    </div>
  </div>
</template>

<style scoped lang="scss">
.hs-scene {
  position: relative;
  width: 100%;
  height: 100%;
  min-height: 420px;
  touch-action: pan-y;
}

.hs-scene-canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  transition: opacity 1.2s var(--hs-ease);
}

.is-ready .hs-scene-canvas {
  opacity: 1;
}

.hs-scene-labels {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.hs-scene-label {
  --x: -999px;
  --y: -999px;

  position: absolute;
  top: 0;
  left: 0;
  display: grid;
  grid-template-columns: auto auto;
  column-gap: 8px;
  align-items: center;
  padding: 8px 12px;
  border: 1px solid rgb(154 170 192 / 22%);
  border-radius: 12px;
  background: rgb(9 16 30 / 72%);
  color: var(--hs-text);
  font-size: 12.5px;
  font-weight: 600;
  white-space: nowrap;
  opacity: 0;
  backdrop-filter: blur(10px);
  transform: translate(calc(var(--x) - 50%), calc(var(--y) - 100% - 34px));
  transition: opacity 0.6s ease;

  .is-ready & {
    opacity: 1;
  }

  i {
    grid-row: span 2;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }

  small {
    grid-column: 2;
    color: var(--hs-muted);
    font-family: var(--hs-font-mono);
    font-size: 10.5px;
    font-weight: 500;
  }

  .is-cyan {
    background: var(--hs-cyan);
    box-shadow: 0 0 12px var(--hs-cyan);
  }

  .is-blue {
    background: var(--hs-blue);
    box-shadow: 0 0 12px var(--hs-blue);
  }

  .is-violet {
    background: var(--hs-violet);
    box-shadow: 0 0 12px var(--hs-violet);
  }
}

.hs-scene-fallback {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
}

@media (width <= 840px) {
  .hs-scene {
    min-height: 380px;
  }

  .hs-scene-label {
    padding: 6px 10px;
    font-size: 11px;

    small {
      display: none;
    }
  }
}
</style>
