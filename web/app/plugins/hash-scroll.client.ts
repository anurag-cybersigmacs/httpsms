// When a website page is opened straight from a link such as
// /features#monitoring, the router tries to scroll before the page has
// rendered and finds no element. Scroll once the first page has finished.
export default defineNuxtPlugin((nuxtApp) => {
  const hash = window.location.hash
  if (hash.length < 2) return

  nuxtApp.hooks.hookOnce('page:finish', () => {
    const route = nuxtApp.$router.currentRoute.value
    if (route.meta.layout !== 'website') return
    requestAnimationFrame(() => {
      document
        .getElementById(decodeURIComponent(hash.slice(1)))
        ?.scrollIntoView({ block: 'start' })
    })
  })
})
