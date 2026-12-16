<script setup lang="ts">
definePageMeta({
  layout: 'website',
  middleware: ['redirect-to-threads'],
})

const appStore = useAppStore()

const title = 'httpSMS: turn your Android phone into a programmable SMS gateway'
const description =
  'Send, receive, schedule and automate SMS through your own Android phone with a secure HTTP API, webhooks, bulk CSV uploads and optional end-to-end encryption. Open source.'

useSeoMeta({
  title,
  description,
  ogTitle: 'Your Phone. Your Network. Your SMS Infrastructure.',
  ogDescription: description,
  ogType: 'website',
  ogUrl: appStore.appData.url || undefined,
  ogImage: 'https://httpsms.com/header.png',
  twitterCard: 'summary_large_image',
  twitterTitle: 'Your Phone. Your Network. Your SMS Infrastructure.',
  twitterDescription: description,
})

useHead({
  script: [
    {
      type: 'application/ld+json',
      innerHTML: JSON.stringify({
        '@context': 'https://schema.org',
        '@type': 'SoftwareApplication',
        name: 'httpSMS',
        applicationCategory: 'CommunicationApplication',
        operatingSystem: 'Android 9+',
        description,
        url: appStore.appData.url || undefined,
        license: 'https://www.gnu.org/licenses/agpl-3.0.html',
        codeRepository: appStore.appData.githubUrl,
      }),
    },
  ],
})
</script>

<template>
  <div class="hs-home">
    <BlackFridayBanner />
    <LandingHero />
    <LandingFacts />
    <LandingHowItWorks />
    <LandingFeaturesIntro />
    <LandingBulk />
    <LandingApi />
    <LandingWebhooks />
    <LandingScheduling />
    <LandingRateControl />
    <LandingDevices />
    <LandingMonitoring />
    <LandingOpenSource />
    <LandingPrivacy />
    <LandingArchitecture />
    <LandingDevelopers />
    <LandingIntegrations />
    <LandingPricing v-if="appStore.billingEnabled" />
    <LandingTestimonials />
    <LandingFaq />
    <LandingFinalCta />
  </div>
</template>

<style scoped>
.hs-home {
  overflow-x: clip;
}

/* Section A follows straight on from the features introduction. */
.hs-home .hs-features-intro + .hs-section {
  padding-top: clamp(40px, 5vw, 72px);
}
</style>
