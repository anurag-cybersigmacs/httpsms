<script setup lang="ts">
import { mdiViewGridPlusOutline } from '@mdi/js'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Features: bulk SMS, scheduling and device control - SigmaMsg',
  description:
    'Send bulk SMS from CSV or Excel files, schedule messages, control your send rate, connect several Android phones and get alerted when a phone goes offline.',
  path: '/features',
  socialTitle: 'A complete messaging toolkit, powered by one Android phone.',
})

const links = [
  { id: 'bulk-sms', label: 'Bulk SMS' },
  { id: 'scheduling', label: 'Scheduling' },
  { id: 'rate-control', label: 'Sending control' },
  { id: 'devices', label: 'Multiple devices' },
  { id: 'monitoring', label: 'Monitoring' },
]
</script>

<template>
  <div class="hs-page">
    <SitePageHero
      crumb="Features"
      eyebrow="Features"
      lead="Everything you need to run messaging from the dashboard: no-code campaigns, scheduling, the controls that keep a SIM card healthy, and alerts when a phone needs attention."
      :links="links"
      :icon="mdiViewGridPlusOutline"
    >
      A complete messaging toolkit,
      <span class="hs-gradient-text">powered by one Android phone.</span>
    </SitePageHero>
    <LandingBulk />
    <LandingScheduling />
    <LandingRateControl />
    <LandingDevices />
    <LandingMonitoring />
    <LandingFinalCta />
  </div>
</template>
