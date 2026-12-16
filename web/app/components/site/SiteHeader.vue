<script setup lang="ts">
import {
  mdiChevronDown,
  mdiMenu,
  mdiClose,
  mdiArrowRight,
  mdiCellphoneLink,
  mdiStairs,
  mdiSitemapOutline,
  mdiFileTableOutline,
  mdiApi,
  mdiWebhook,
  mdiCalendarClockOutline,
  mdiSpeedometer,
  mdiCellphoneKey,
  mdiHeartPulse,
  mdiSourceBranch,
  mdiShieldLockOutline,
  mdiBellRingOutline,
  mdiBullhornOutline,
  mdiMessageReplyTextOutline,
  mdiRobotOutline,
  mdiServerSecurity,
  mdiBookOpenPageVariantOutline,
  mdiCodeBraces,
  mdiGithub,
  mdiCreation,
  mdiPost,
  mdiHelpCircleOutline,
  mdiForumOutline,
  mdiCircleMedium,
  mdiLightbulbOnOutline,
  mdiDownload,
  mdiOpenInNew,
  mdiViewGridPlusOutline,
  mdiApps,
} from '@mdi/js'

const props = defineProps<{
  activeSection: string | null
}>()

const emit = defineEmits<{
  pricing: []
}>()

const route = useRoute()
const authStore = useAuthStore()
const appStore = useAppStore()

interface NavItem {
  label: string
  text: string
  icon: string
  to?: string
  href?: string
  download?: boolean
}

interface NavGroup {
  id: string
  label: string
  wide?: boolean
  items: NavItem[]
}

const groups = computed<NavGroup[]>(() => [
  {
    id: 'platform',
    label: 'Platform',
    items: [
      {
        label: 'Platform overview',
        text: 'How httpSMS works under the hood',
        icon: mdiCellphoneLink,
        to: '/platform',
      },
      {
        label: 'How it works',
        text: 'Three steps to your first message',
        icon: mdiStairs,
        to: '/#how-it-works',
      },
      {
        label: 'Architecture',
        text: 'Follow a message through the system',
        icon: mdiSitemapOutline,
        to: '/platform#architecture',
      },
      {
        label: 'Privacy & encryption',
        text: 'What is protected, and where',
        icon: mdiShieldLockOutline,
        to: '/platform#privacy',
      },
      {
        label: 'Open source',
        text: 'AGPL-3.0 on GitHub',
        icon: mdiSourceBranch,
        to: '/platform#open-source',
      },
    ],
  },
  {
    id: 'features',
    label: 'Features',
    wide: true,
    items: [
      {
        label: 'All features',
        text: 'The complete messaging toolkit',
        icon: mdiViewGridPlusOutline,
        to: '/features',
      },
      {
        label: 'Bulk SMS',
        text: 'CSV and Excel campaigns',
        icon: mdiFileTableOutline,
        to: '/features#bulk-sms',
      },
      {
        label: 'Scheduling',
        text: 'Send at the right time',
        icon: mdiCalendarClockOutline,
        to: '/features#scheduling',
      },
      {
        label: 'Sending control',
        text: 'Rates, retries and expiry',
        icon: mdiSpeedometer,
        to: '/features#rate-control',
      },
      {
        label: 'Multiple devices',
        text: 'Phone API keys',
        icon: mdiCellphoneKey,
        to: '/features#devices',
      },
      {
        label: 'Monitoring',
        text: 'Heartbeats and alerts',
        icon: mdiHeartPulse,
        to: '/features#monitoring',
      },
      {
        label: 'REST API',
        text: 'Send, receive and manage',
        icon: mdiApi,
        to: '/developers#api',
      },
      {
        label: 'Webhooks',
        text: 'Real-time events',
        icon: mdiWebhook,
        to: '/developers#webhooks',
      },
      {
        label: 'Encryption',
        text: 'Optional end-to-end AES-256',
        icon: mdiShieldLockOutline,
        to: '/platform#privacy',
      },
    ],
  },
  {
    id: 'solutions',
    label: 'Solutions',
    items: [
      {
        label: 'All solutions',
        text: 'Common ways to use httpSMS',
        icon: mdiLightbulbOnOutline,
        to: '/solutions',
      },
      {
        label: 'Alerts & notifications',
        text: 'Transactional SMS from your own code',
        icon: mdiBellRingOutline,
        to: '/solutions#alerts',
      },
      {
        label: 'Campaigns',
        text: 'Personalised messages from a spreadsheet',
        icon: mdiBullhornOutline,
        to: '/solutions#campaigns',
      },
      {
        label: 'Two-way conversations',
        text: 'Receive replies and react in real time',
        icon: mdiMessageReplyTextOutline,
        to: '/solutions#conversations',
      },
      {
        label: 'No-code automation',
        text: 'Zapier and Google Sheets workflows',
        icon: mdiRobotOutline,
        to: '/solutions#integrations',
      },
      {
        label: 'Self-hosted messaging',
        text: 'Run the whole stack on your servers',
        icon: mdiServerSecurity,
        to: '/solutions#self-hosted',
      },
    ],
  },
  {
    id: 'developers',
    label: 'Developers',
    items: [
      {
        label: 'Developer hub',
        text: 'SDKs, REST API and webhooks',
        icon: mdiApps,
        to: '/developers',
      },
      {
        label: 'Code examples',
        text: 'JavaScript, Go and cURL',
        icon: mdiCodeBraces,
        to: '/developers#code-examples',
      },
      {
        label: 'Documentation',
        text: 'Guides for every feature',
        icon: mdiBookOpenPageVariantOutline,
        href: appStore.appData.documentationUrl,
      },
      {
        label: 'API reference',
        text: 'Every endpoint and parameter',
        icon: mdiApi,
        href: 'https://api.httpsms.com/index.html',
      },
      {
        label: 'Webhooks guide',
        text: 'Events, payloads and signing',
        icon: mdiWebhook,
        href: 'https://docs.httpsms.com/webhooks/introduction',
      },
      {
        label: 'GitHub',
        text: 'Source code and issues',
        icon: mdiGithub,
        href: appStore.appData.githubUrl,
      },
      {
        label: 'Sandbox',
        text: 'Try httpSMS in a demo app',
        icon: mdiCreation,
        href: 'https://sandbox.httpsms.com',
      },
    ],
  },
  {
    id: 'resources',
    label: 'Resources',
    items: [
      {
        label: 'Blog',
        text: 'Guides and tutorials',
        icon: mdiPost,
        to: '/blog',
      },
      {
        label: 'FAQ',
        text: 'Answers to common questions',
        icon: mdiHelpCircleOutline,
        to: '/faq',
      },
      {
        label: 'Community',
        text: 'Chat with us on Discord',
        icon: mdiForumOutline,
        href: 'https://discord.gg/kGk8HVqeEZ',
      },
      {
        label: 'Site status',
        text: 'Service availability',
        icon: mdiCircleMedium,
        href: 'https://status.httpsms.com',
      },
      {
        label: 'Request a feature',
        text: 'Suggest and vote on ideas',
        icon: mdiLightbulbOnOutline,
        href: 'https://httpsms.featurebase.app',
      },
      {
        label: 'Android app',
        text: 'Download the gateway APK',
        icon: mdiDownload,
        href: appStore.appData.appDownloadUrl,
        download: true,
      },
    ],
  },
])

// The nav group each website page belongs to, for the active state.
const pageGroup: Record<string, string> = {
  '/platform': 'platform',
  '/features': 'features',
  '/solutions': 'solutions',
  '/developers': 'developers',
  '/faq': 'resources',
}

// On the homepage, sections that map to a group while they are on screen.
const homeSectionGroup: Record<string, string> = {
  'how-it-works': 'platform',
  pricing: 'pricing',
}

const isHome = computed(() => route.name === 'index')
// Static hosting serves pages as folders, so paths can end with a slash.
const currentPath = computed(() => route.path.replace(/\/+$/, '') || '/')
const activeGroup = computed(() => {
  if (currentPath.value.startsWith('/blog')) return 'resources'
  const group = pageGroup[currentPath.value]
  if (group) return group
  if (!isHome.value || !props.activeSection) return null
  return homeSectionGroup[props.activeSection] ?? null
})

const loggedOut = computed(
  () => authStore.authStateChanged && authStore.authUser === null,
)
const loggedIn = computed(
  () => authStore.authStateChanged && authStore.authUser !== null,
)

/* ------------------------------------------------------------ scrolling */

const scrolled = ref(false)
function onScroll() {
  scrolled.value = window.scrollY > 12
}

/* ----------------------------------------------------- desktop dropdowns */

const openGroup = ref<string | null>(null)
const navRoot = ref<HTMLElement | null>(null)
const triggerRefs = new Map<string, HTMLButtonElement>()
let closeTimer: ReturnType<typeof setTimeout> | undefined
const canHover = ref(false)

function setTrigger(id: string) {
  return (el: unknown) => {
    if (el instanceof HTMLButtonElement) triggerRefs.set(id, el)
    else triggerRefs.delete(id)
  }
}

function openMenu(id: string) {
  clearTimeout(closeTimer)
  openGroup.value = id
}

function scheduleClose() {
  clearTimeout(closeTimer)
  closeTimer = setTimeout(() => (openGroup.value = null), 140)
}

function onTriggerClick(id: string) {
  clearTimeout(closeTimer)
  openGroup.value = openGroup.value === id ? null : id
}

function onGroupFocusOut(event: FocusEvent, id: string) {
  const next = event.relatedTarget as Node | null
  const group = (event.currentTarget as HTMLElement) ?? null
  if (openGroup.value === id && (!next || !group?.contains(next))) {
    openGroup.value = null
  }
}

function onDocumentPointer(event: PointerEvent) {
  if (!navRoot.value?.contains(event.target as Node)) openGroup.value = null
}

/* ------------------------------------------------------------ mobile menu */

const mobileOpen = ref(false)
const mobileExpanded = ref<string | null>('features')
const menuButton = ref<HTMLButtonElement | null>(null)

function toggleMobile() {
  mobileOpen.value = !mobileOpen.value
}

watch(mobileOpen, (value) => {
  document.documentElement.classList.toggle('hs-menu-open', value)
})

function onKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  if (openGroup.value) {
    const trigger = triggerRefs.get(openGroup.value)
    openGroup.value = null
    trigger?.focus()
  }
  if (mobileOpen.value) {
    mobileOpen.value = false
    menuButton.value?.focus()
  }
}

function closeAll() {
  openGroup.value = null
  mobileOpen.value = false
}

// Clicking a link to the section you are already on does not trigger a
// navigation, so scroll there directly.
function onInternalClick(to: string) {
  closeAll()
  const [path, hash] = to.split('#')
  if (!hash || (path || '/') !== currentPath.value) return
  if (route.hash !== `#${hash}`) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)')
  document
    .getElementById(hash)
    ?.scrollIntoView({ behavior: reduced.matches ? 'auto' : 'smooth' })
}

function onPricing() {
  closeAll()
  emit('pricing')
}

watch(
  () => route.fullPath,
  () => closeAll(),
)

let desktopQuery: MediaQueryList | null = null
function onDesktopChange(event: MediaQueryListEvent) {
  if (event.matches) mobileOpen.value = false
}

onMounted(() => {
  canHover.value = window.matchMedia(
    '(hover: hover) and (pointer: fine)',
  ).matches
  desktopQuery = window.matchMedia('(width > 1145px)')
  desktopQuery.addEventListener('change', onDesktopChange)
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('pointerdown', onDocumentPointer)
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  clearTimeout(closeTimer)
  desktopQuery?.removeEventListener('change', onDesktopChange)
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('pointerdown', onDocumentPointer)
  document.removeEventListener('keydown', onKeydown)
  document.documentElement.classList.remove('hs-menu-open')
})
</script>

<template>
  <header
    class="hs-nav"
    :class="{
      'is-solid': scrolled || !isHome || mobileOpen,
      'is-menu-open': mobileOpen,
    }"
  >
    <div class="hs-nav-inner hs-container">
      <NuxtLink to="/" class="hs-nav-brand" aria-label="httpSMS home">
        <img src="/img/logo.svg" alt="" width="34" height="34" />
        <span>httpSMS</span>
      </NuxtLink>

      <nav ref="navRoot" class="hs-nav-links" aria-label="Main">
        <ul>
          <li
            v-for="group in groups"
            :key="group.id"
            class="hs-nav-group"
            @mouseenter="canHover && openMenu(group.id)"
            @mouseleave="canHover && scheduleClose()"
            @focusout="onGroupFocusOut($event, group.id)"
          >
            <button
              :ref="setTrigger(group.id)"
              type="button"
              class="hs-nav-trigger"
              :class="{
                'is-active': activeGroup === group.id,
                'is-open': openGroup === group.id,
              }"
              :aria-expanded="openGroup === group.id"
              :aria-controls="`nav-panel-${group.id}`"
              @click="onTriggerClick(group.id)"
            >
              {{ group.label }}
              <LandingIcon :path="mdiChevronDown" />
            </button>
            <Transition name="hs-drop">
              <div
                v-show="openGroup === group.id"
                :id="`nav-panel-${group.id}`"
                class="hs-nav-panel"
                :class="{ 'is-wide': group.wide }"
              >
                <ul>
                  <li v-for="item in group.items" :key="item.label">
                    <NuxtLink
                      v-if="item.to"
                      :to="item.to"
                      class="hs-nav-item"
                      @click="onInternalClick(item.to)"
                    >
                      <span class="hs-nav-item-icon"
                        ><LandingIcon :path="item.icon"
                      /></span>
                      <span>
                        <strong>{{ item.label }}</strong>
                        <small>{{ item.text }}</small>
                      </span>
                    </NuxtLink>
                    <a
                      v-else
                      :href="item.href"
                      class="hs-nav-item"
                      :download="item.download || undefined"
                      :target="item.download ? undefined : '_blank'"
                      :rel="item.download ? undefined : 'noopener'"
                      @click="closeAll"
                    >
                      <span class="hs-nav-item-icon"
                        ><LandingIcon :path="item.icon"
                      /></span>
                      <span>
                        <strong
                          >{{ item.label }}
                          <LandingIcon
                            v-if="!item.download"
                            class="hs-nav-ext"
                            :path="mdiOpenInNew"
                        /></strong>
                        <small>{{ item.text }}</small>
                      </span>
                    </a>
                  </li>
                </ul>
              </div>
            </Transition>
          </li>
          <li v-if="appStore.billingEnabled">
            <button
              type="button"
              class="hs-nav-trigger"
              :class="{ 'is-active': activeGroup === 'pricing' }"
              @click="onPricing"
            >
              Pricing
            </button>
          </li>
        </ul>
      </nav>

      <div class="hs-nav-actions">
        <NuxtLink
          v-show="loggedOut"
          :to="{ name: 'login' }"
          class="hs-nav-login"
        >
          Login
        </NuxtLink>
        <NuxtLink
          v-show="loggedOut"
          :to="{ name: 'login' }"
          class="hs-btn hs-btn-primary hs-btn-sm"
        >
          Get Started
        </NuxtLink>
        <div v-show="loggedIn" class="position-relative d-inline-block">
          <NuxtLink
            :to="{ name: 'threads' }"
            class="hs-btn hs-btn-primary hs-btn-sm"
          >
            Dashboard
          </NuxtLink>
          <RedirectPromptPopover />
        </div>
        <button
          ref="menuButton"
          type="button"
          class="hs-nav-burger"
          :aria-expanded="mobileOpen"
          aria-controls="hs-mobile-menu"
          :aria-label="mobileOpen ? 'Close menu' : 'Open menu'"
          @click="toggleMobile"
        >
          <LandingIcon :path="mobileOpen ? mdiClose : mdiMenu" />
        </button>
      </div>
    </div>

    <Transition name="hs-sheet">
      <div
        v-show="mobileOpen"
        id="hs-mobile-menu"
        class="hs-mobile"
        role="dialog"
        aria-modal="true"
        aria-label="Menu"
      >
        <nav class="hs-container" aria-label="Mobile">
          <div
            v-for="group in groups"
            :key="group.id"
            class="hs-mobile-group"
            :class="{ 'is-open': mobileExpanded === group.id }"
          >
            <button
              type="button"
              class="hs-mobile-trigger"
              :aria-expanded="mobileExpanded === group.id"
              :aria-controls="`mobile-panel-${group.id}`"
              @click="
                mobileExpanded = mobileExpanded === group.id ? null : group.id
              "
            >
              {{ group.label }}
              <LandingIcon :path="mdiChevronDown" />
            </button>
            <ul
              v-show="mobileExpanded === group.id"
              :id="`mobile-panel-${group.id}`"
            >
              <li v-for="item in group.items" :key="item.label">
                <NuxtLink
                  v-if="item.to"
                  :to="item.to"
                  @click="onInternalClick(item.to)"
                >
                  <LandingIcon :path="item.icon" />{{ item.label }}
                </NuxtLink>
                <a
                  v-else
                  :href="item.href"
                  :download="item.download || undefined"
                  :target="item.download ? undefined : '_blank'"
                  :rel="item.download ? undefined : 'noopener'"
                  @click="closeAll"
                >
                  <LandingIcon :path="item.icon" />{{ item.label }}
                </a>
              </li>
            </ul>
          </div>
          <button
            v-if="appStore.billingEnabled"
            type="button"
            class="hs-mobile-trigger"
            @click="onPricing"
          >
            Pricing
          </button>
          <div class="hs-mobile-actions">
            <NuxtLink
              v-show="loggedOut"
              :to="{ name: 'login' }"
              class="hs-btn hs-btn-ghost"
              @click="closeAll"
            >
              Login
            </NuxtLink>
            <NuxtLink
              v-show="loggedOut"
              :to="{ name: 'login' }"
              class="hs-btn hs-btn-primary"
              @click="closeAll"
            >
              Get Started Free
              <LandingIcon class="hs-btn-arrow" :path="mdiArrowRight" />
            </NuxtLink>
            <NuxtLink
              v-show="loggedIn"
              :to="{ name: 'threads' }"
              class="hs-btn hs-btn-primary"
              @click="closeAll"
            >
              Open Dashboard
              <LandingIcon class="hs-btn-arrow" :path="mdiArrowRight" />
            </NuxtLink>
          </div>
        </nav>
      </div>
    </Transition>
  </header>
</template>

<style scoped lang="scss">
.hs-nav {
  position: fixed;
  top: 0;
  right: 0;
  left: 0;
  z-index: 1006;
  border-bottom: 1px solid transparent;
  transition:
    background-color 0.35s ease,
    border-color 0.35s ease,
    backdrop-filter 0.35s ease;

  &.is-solid {
    border-bottom-color: var(--hs-line);
    background: rgb(7 11 20 / 78%);
    backdrop-filter: blur(18px) saturate(140%);
  }
}

.hs-nav-inner {
  display: flex;
  gap: 24px;
  align-items: center;
  height: var(--hs-nav-h);
}

.hs-nav-brand {
  display: inline-flex;
  flex: none;
  gap: 10px;
  align-items: center;
  color: var(--hs-text);
  font-family: var(--hs-font-display);
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -0.02em;
  text-decoration: none;

  img {
    width: 34px;
    height: 34px;
    filter: drop-shadow(0 0 12px rgb(0 212 255 / 35%));
  }
}

.hs-nav-links {
  flex: 1;

  > ul {
    display: flex;
    gap: 2px;
    justify-content: center;
    margin: 0;
    padding: 0;
    list-style: none;
  }
}

.hs-nav-group {
  position: relative;
}

.hs-nav-trigger {
  position: relative;
  display: inline-flex;
  gap: 4px;
  align-items: center;
  height: 40px;
  padding: 0 14px;
  border: 0;
  border-radius: 10px;
  background: none;
  color: #c9d4e5;
  font: inherit;
  font-size: 14.5px;
  font-weight: 500;
  cursor: pointer;
  transition:
    color 0.2s ease,
    background-color 0.2s ease;

  svg {
    width: 16px;
    height: 16px;
    opacity: 0.7;
    transition: transform 0.3s var(--hs-ease);
  }

  &:hover,
  &.is-open {
    background: rgb(255 255 255 / 5%);
    color: var(--hs-text);
  }

  &.is-open svg {
    transform: rotate(180deg);
  }

  &.is-active {
    color: var(--hs-text);
  }

  &.is-active::after {
    position: absolute;
    right: 14px;
    bottom: 3px;
    left: 14px;
    height: 2px;
    border-radius: 2px;
    background: linear-gradient(90deg, var(--hs-cyan), var(--hs-violet));
    content: '';
  }
}

.hs-nav-panel {
  position: absolute;
  top: calc(100% + 10px);
  left: 50%;
  width: 340px;
  padding: 10px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 18px;
  background: rgb(12 20 36 / 96%);
  box-shadow: 0 40px 80px -30px rgb(0 0 0 / 90%);
  backdrop-filter: blur(20px);
  transform: translateX(-50%);

  &::before {
    position: absolute;
    top: -12px;
    right: 0;
    left: 0;
    height: 12px;
    content: '';
  }

  &.is-wide {
    width: 600px;

    ul {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  ul {
    display: grid;
    gap: 2px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
}

.hs-nav-item {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 10px 12px;
  border-radius: 12px;
  color: var(--hs-text);
  text-decoration: none;
  transition: background-color 0.2s ease;

  strong {
    display: flex;
    gap: 4px;
    align-items: center;
    font-size: 14px;
    font-weight: 600;
  }

  small {
    display: block;
    margin-top: 1px;
    color: var(--hs-muted);
    font-size: 12.5px;
    line-height: 1.4;
  }

  &:hover {
    background: rgb(0 212 255 / 7%);
  }

  &:hover .hs-nav-item-icon {
    border-color: rgb(0 212 255 / 50%);
    color: var(--hs-cyan);
  }
}

.hs-nav-ext {
  width: 12px;
  height: 12px;
  color: var(--hs-dim);
}

.hs-nav-item-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 10px;
  background: rgb(255 255 255 / 3%);
  color: #a9b8cd;
  transition:
    border-color 0.2s ease,
    color 0.2s ease;

  svg {
    width: 18px;
    height: 18px;
  }
}

.hs-drop-enter-active,
.hs-drop-leave-active {
  transition:
    opacity 0.22s ease,
    transform 0.28s var(--hs-ease);
}

.hs-drop-enter-from,
.hs-drop-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(-6px);
}

.hs-nav-actions {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
  margin-left: auto;
}

.hs-nav-login {
  padding: 8px 12px;
  border-radius: 10px;
  color: #c9d4e5;
  font-size: 14.5px;
  font-weight: 500;
  text-decoration: none;

  &:hover {
    color: var(--hs-text);
  }
}

.hs-nav-burger {
  display: none;
  place-items: center;
  width: 42px;
  height: 42px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 12px;
  background: rgb(255 255 255 / 4%);
  color: var(--hs-text);
  cursor: pointer;

  svg {
    width: 22px;
    height: 22px;
  }
}

.hs-mobile {
  position: fixed;
  top: var(--hs-nav-h);
  right: 0;
  bottom: 0;
  left: 0;
  overflow-y: auto;
  padding: 12px 0 32px;
  border-top: 1px solid var(--hs-line);
  background: rgb(7 11 20 / 98%);
  overscroll-behavior: contain;
}

.hs-mobile-group {
  border-bottom: 1px solid var(--hs-line);

  ul {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px 12px;
    margin: 0;
    padding: 0 0 16px;
    list-style: none;
  }

  a {
    display: flex;
    gap: 10px;
    align-items: center;
    padding: 10px 4px;
    color: #d4ddec;
    font-size: 15px;
    text-decoration: none;
  }

  a svg {
    flex: none;
    width: 18px;
    height: 18px;
    color: var(--hs-cyan);
  }
}

.hs-mobile-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 18px 4px;
  border: 0;
  background: none;
  color: var(--hs-text);
  font: inherit;
  font-family: var(--hs-font-display);
  font-size: 20px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;

  svg {
    width: 22px;
    height: 22px;
    color: var(--hs-muted);
    transition: transform 0.3s var(--hs-ease);
  }

  &[aria-expanded='true'] svg {
    transform: rotate(180deg);
  }
}

.hs-mobile-actions {
  display: grid;
  gap: 10px;
  margin-top: 24px;
}

.hs-sheet-enter-active,
.hs-sheet-leave-active {
  transition:
    opacity 0.25s ease,
    transform 0.3s var(--hs-ease);
}

.hs-sheet-enter-from,
.hs-sheet-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

@media (width <= 1145px) {
  .hs-nav-links {
    display: none;
  }

  .hs-nav-burger {
    display: grid;
  }
}

@media (width <= 600px) {
  .hs-nav-login {
    display: none;
  }

  .hs-nav-brand {
    font-size: 19px;
  }

  .hs-mobile-group ul {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width <= 380px) {
  .hs-nav-actions .hs-btn {
    padding: 0 12px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-drop-enter-active,
  .hs-drop-leave-active,
  .hs-sheet-enter-active,
  .hs-sheet-leave-active {
    transition: none;
  }
}
</style>
