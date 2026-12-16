<script setup lang="ts">
withDefaults(
  defineProps<{
    eyebrow?: string
    lead?: string
    align?: 'left' | 'center'
    tone?: 'cyan' | 'violet'
    tag?: 'h1' | 'h2' | 'h3'
    headingId?: string
  }>(),
  {
    eyebrow: '',
    lead: '',
    align: 'left',
    tone: 'cyan',
    tag: 'h2',
    headingId: undefined,
  },
)
</script>

<template>
  <header v-reveal class="hs-heading" :class="`is-${align}`">
    <p
      v-if="eyebrow"
      class="hs-eyebrow"
      :class="{ 'hs-eyebrow-violet': tone === 'violet' }"
    >
      {{ eyebrow }}
    </p>
    <component
      :is="tag"
      :id="headingId"
      :class="tag === 'h3' ? 'hs-h3' : 'hs-h2'"
    >
      <slot />
    </component>
    <p v-if="lead" class="hs-lead">{{ lead }}</p>
    <slot name="after" />
  </header>
</template>

<style scoped>
.hs-heading.is-center {
  display: flex;
  flex-direction: column;
  align-items: center;
  max-width: 860px;
  margin-inline: auto;
  text-align: center;
}

.hs-heading.is-center .hs-lead {
  margin-inline: auto;
}
</style>
