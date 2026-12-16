import type { RouterConfig } from 'nuxt/schema'

// Smooth scrolling for in-page links such as /#features, unless the visitor
// prefers reduced motion. Only hash navigation uses this setting.
const reducedMotion =
  typeof window !== 'undefined' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches

export default {
  scrollBehaviorType: reducedMotion ? 'auto' : 'smooth',
} satisfies RouterConfig
