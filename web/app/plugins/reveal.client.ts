// v-reveal: fade and slide an element in the first time it scrolls into view.
// Usage: <div v-reveal> or <div v-reveal="120"> for a 120ms delay.
// Content stays visible when IntersectionObserver is missing or the user
// prefers reduced motion (see .hs-reveal in assets/styles/site.scss).
export default defineNuxtPlugin((nuxtApp) => {
  const reducedMotion = window.matchMedia(
    '(prefers-reduced-motion: reduce)',
  ).matches
  const supported = 'IntersectionObserver' in window

  const observer = supported
    ? new IntersectionObserver(
        (entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) {
              entry.target.classList.add('is-revealed')
              observer?.unobserve(entry.target)
            }
          }
        },
        { rootMargin: '0px 0px -8% 0px', threshold: 0.12 },
      )
    : null

  nuxtApp.vueApp.directive<HTMLElement, number | undefined>('reveal', {
    mounted(el, binding) {
      if (!observer || reducedMotion) return
      el.classList.add('hs-reveal')
      if (binding.value)
        el.style.setProperty('--hs-delay', `${binding.value}ms`)
      observer.observe(el)
    },
    unmounted(el) {
      observer?.unobserve(el)
    },
  })
})
