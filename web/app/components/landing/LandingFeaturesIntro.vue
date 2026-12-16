<script setup lang="ts">
const features = [
  { id: 'bulk-sms', label: 'Bulk campaigns' },
  { id: 'api', label: 'REST API' },
  { id: 'webhooks', label: 'Webhooks' },
  { id: 'scheduling', label: 'Scheduling' },
  { id: 'rate-control', label: 'Sending control' },
  { id: 'devices', label: 'Multiple devices' },
  { id: 'monitoring', label: 'Monitoring' },
  { id: 'open-source', label: 'Open source' },
  { id: 'privacy', label: 'Encryption' },
]
</script>

<template>
  <section
    id="features"
    class="hs-features-intro hs-anchor"
    aria-labelledby="features-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        eyebrow="The platform"
        heading-id="features-title"
        lead="Everything a messaging stack needs, running on hardware you already own: no-code campaigns, a developer API, real-time events, scheduling and the controls that keep a SIM card healthy."
      >
        A complete messaging toolkit,<br />
        <span class="hs-gradient-text">powered by one Android phone.</span>
      </LandingSectionHeading>
      <nav v-reveal="100" class="hs-features-index" aria-label="Features">
        <NuxtLink
          v-for="(feature, index) in features"
          :key="feature.id"
          :to="{ path: '/', hash: `#${feature.id}` }"
          class="hs-features-chip"
        >
          <span class="hs-mono">{{ String(index + 1).padStart(2, '0') }}</span>
          {{ feature.label }}
        </NuxtLink>
      </nav>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-features-intro {
  padding: clamp(84px, 10vw, 150px) 0 clamp(24px, 4vw, 48px);
}

.hs-features-index {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 40px;
}

.hs-features-chip {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border: 1px solid var(--hs-line);
  border-radius: 999px;
  background: rgb(16 28 48 / 50%);
  color: #d4ddec;
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition:
    border-color 0.25s ease,
    background-color 0.25s ease,
    transform 0.35s var(--hs-ease);

  span {
    color: var(--hs-cyan);
    font-size: 11.5px;
  }

  &:hover {
    border-color: rgb(0 212 255 / 40%);
    background: rgb(0 212 255 / 7%);
    transform: translateY(-2px);
  }
}
</style>
