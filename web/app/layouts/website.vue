<script setup lang="ts">
const router = useRouter()
const route = useRoute()

const isHome = computed(() => route.name === 'index')

function goToPricing() {
  if (route.name === 'index') {
    document.getElementById('pricing')?.scrollIntoView({ behavior: 'smooth' })
  } else {
    router.push('/').then(() => {
      setTimeout(() => {
        document
          .getElementById('pricing')
          ?.scrollIntoView({ behavior: 'smooth' })
      }, 300)
    })
  }
}

// Track which homepage section is in the middle of the screen, so the
// navigation can highlight the matching group.
const activeSection = ref<string | null>(null)
let sectionObserver: IntersectionObserver | null = null
let scanTimer: ReturnType<typeof setTimeout> | undefined

function observeSections() {
  sectionObserver?.disconnect()
  activeSection.value = null
  if (!isHome.value || !('IntersectionObserver' in window)) return
  sectionObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) activeSection.value = entry.target.id
      }
    },
    { rootMargin: '-45% 0px -50% 0px' },
  )
  document
    .querySelectorAll<HTMLElement>('#main-content section[id]')
    .forEach((section) => sectionObserver?.observe(section))
}

watch(
  () => route.path,
  () => {
    clearTimeout(scanTimer)
    scanTimer = setTimeout(observeSections, 300)
  },
)

onMounted(() => {
  scanTimer = setTimeout(observeSections, 300)
})

onBeforeUnmount(() => {
  clearTimeout(scanTimer)
  sectionObserver?.disconnect()
})
</script>

<template>
  <v-app class="hs-site">
    <a href="#main-content" class="hs-skip-link">Skip to content</a>
    <SiteHeader :active-section="activeSection" @pricing="goToPricing" />
    <v-main id="main-content" tabindex="-1">
      <AppToast />
      <div v-if="!isHome" class="hs-nav-spacer" aria-hidden="true" />
      <slot />
    </v-main>
    <SiteFooter @pricing="goToPricing" />
  </v-app>
</template>

<style scoped>
.hs-nav-spacer {
  height: var(--hs-nav-h);
}

#main-content:focus {
  outline: none;
}
</style>
