<script setup lang="ts">
definePageMeta({ layout: 'website' })

useSitePageSeo({
  title: 'Frequently asked questions - httpSMS',
  description:
    'Answers about supported Android versions, sending limits, sender numbers, API keys, multiple phones, incoming messages, bulk SMS and encryption in httpSMS.',
  path: '/faq',
})
</script>

<template>
  <div class="hs-page">
    <LandingFaq heading-tag="h1" />
    <LandingFinalCta />
  </div>
</template>
