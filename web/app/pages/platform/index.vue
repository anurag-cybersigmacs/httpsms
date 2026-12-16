<script setup lang="ts">
import { mdiSitemapOutline } from '@mdi/js'

definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Platform: architecture, encryption and open source - SigmaMsg',
  description:
    'See how a message moves from your Android phone through the SigmaMsg platform, what HTTPS and optional AES-256 encryption protect, and audit the AGPL-3.0 source code.',
  path: '/platform',
  socialTitle: 'How SigmaMsg works under the hood.',
})

const links = [
  { id: 'architecture', label: 'Architecture' },
  { id: 'privacy', label: 'Privacy & encryption' },
  { id: 'open-source', label: 'Open source' },
]
</script>

<template>
  <div class="hs-page">
    <SitePageHero
      crumb="Platform"
      eyebrow="Platform"
      lead="Follow a message from your phone to its recipient, see exactly which layers are encrypted, and read every line of the code that handles it."
      :links="links"
      :icon="mdiSitemapOutline"
    >
      How SigmaMsg works
      <span class="hs-gradient-text">under the hood.</span>
    </SitePageHero>
    <LandingArchitecture />
    <LandingPrivacy />
    <LandingOpenSource />
    <LandingFinalCta />
  </div>
</template>
