<script setup lang="ts">
// Counts up to `value` the first time it scrolls into view. Only use it for
// numbers that describe the software itself (limits, versions, key sizes).
const props = withDefaults(
  defineProps<{
    value: number
    duration?: number
  }>(),
  { duration: 1600 },
)

const el = ref<HTMLElement | null>(null)
const display = ref(props.value)
const formatter = new Intl.NumberFormat('en-US')
let observer: IntersectionObserver | null = null
let frame = 0

function animate() {
  const start = performance.now()
  const step = (now: number) => {
    const progress = Math.min(1, (now - start) / props.duration)
    const eased = 1 - Math.pow(1 - progress, 4)
    display.value = Math.round(props.value * eased)
    if (progress < 1) frame = requestAnimationFrame(step)
  }
  frame = requestAnimationFrame(step)
}

onMounted(() => {
  const reducedMotion = window.matchMedia(
    '(prefers-reduced-motion: reduce)',
  ).matches
  if (reducedMotion || !('IntersectionObserver' in window) || !el.value) return
  display.value = 0
  observer = new IntersectionObserver(
    ([entry]) => {
      if (entry?.isIntersecting) {
        observer?.disconnect()
        animate()
      }
    },
    { threshold: 0.4 },
  )
  observer.observe(el.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(frame)
})
</script>

<template>
  <span ref="el" class="hs-counter">
    <span aria-hidden="true">{{ formatter.format(display) }}</span>
    <span class="hs-sr-only">{{ formatter.format(value) }}</span>
  </span>
</template>

<style scoped>
.hs-counter {
  font-variant-numeric: tabular-nums;
}

.hs-sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
</style>
