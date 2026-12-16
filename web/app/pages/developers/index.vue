<script setup lang="ts">
import { mdiCodeBraces } from '@mdi/js'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Developers: SMS API, SDKs and webhooks - httpSMS',
  description:
    'Send and receive SMS from your own code with the httpSMS REST API, the official JavaScript and Go SDKs, and webhooks that push message events to your app.',
  path: '/developers',
  socialTitle: 'Build SMS into your app with a REST API, webhooks and SDKs.',
})

const links = [
  { id: 'code-examples', label: 'Code examples' },
  { id: 'api', label: 'REST API' },
  { id: 'webhooks', label: 'Webhooks' },
]
</script>

<template>
  <div class="hs-page">
    <SitePageHero
      crumb="Developers"
      eyebrow="Developer hub"
      lead="Authenticate with an API key, send your first message in a few lines of code, and let webhooks tell your app the moment something changes."
      :links="links"
      :icon="mdiCodeBraces"
    >
      Build SMS into your app with
      <span class="hs-gradient-text">a REST API, webhooks and SDKs.</span>
    </SitePageHero>
    <LandingDevelopers />
    <LandingApi />
    <LandingWebhooks />
    <LandingFinalCta />
  </div>
</template>
