import { useAppStore } from '../stores/app'

// Redirects away from billing pages when billing is disabled (self-hosted deployments).
export default defineNuxtRouteMiddleware(() => {
  if (!useAppStore().billingEnabled) {
    return navigateTo('/threads', { replace: true })
  }
})
