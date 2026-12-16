<script setup lang="ts">
import { mdiLightbulbOnOutline } from '@mdi/js'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Solutions: SMS alerts, campaigns and automation - SigmaMsg',
  description:
    'Use your Android phone for SMS alerts, bulk campaigns, two-way conversations, device monitoring and no-code automation with Zapier and Google Sheets.',
  path: '/solutions',
  socialTitle: 'SMS for alerts, campaigns, conversations and automation.',
})

const links = [
  { id: 'use-cases', label: 'Use cases' },
  { id: 'integrations', label: 'Integrations' },
]
</script>

<template>
  <div class="hs-page">
    <SitePageHero
      crumb="Solutions"
      eyebrow="Solutions"
      lead="From one-time passwords to spreadsheet-driven campaigns, these are the patterns people build on SigmaMsg, and the tools they connect it to."
      :links="links"
      :icon="mdiLightbulbOnOutline"
    >
      SMS for alerts, campaigns,
      <span class="hs-gradient-text">conversations and automation.</span>
    </SitePageHero>
    <LandingUseCases />
    <LandingIntegrations />
    <LandingFinalCta />
  </div>
</template>
