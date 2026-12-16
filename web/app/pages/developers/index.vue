<script setup lang="ts">
import { mdiCodeBraces } from '@mdi/js'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Developers: SMS API, code examples and webhooks - SigmaMsg',
  description:
    'Send and receive SMS from your own code with the SigmaMsg REST API, plain HTTP examples for any language, and webhooks that push message events to your app.',
  path: '/developers',
  socialTitle: 'Build SMS into your app with a REST API and webhooks.',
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
      <span class="hs-gradient-text">a simple REST API and webhooks.</span>
    </SitePageHero>
    <LandingDevelopers />
    <LandingApi />
    <LandingWebhooks />
    <LandingFinalCta />
  </div>
</template>
