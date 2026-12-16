<script setup lang="ts">
// Renders an @mdi/js path as an inline SVG that inherits size and colour from
// its parent, so it fits the hs-* button and chip styles.
defineProps<{
  path: string
  label?: string
}>()
</script>

<template>
  <svg
    viewBox="0 0 24 24"
    focusable="false"
    :role="label ? 'img' : undefined"
    :aria-label="label"
    :aria-hidden="label ? undefined : 'true'"
  >
    <path :d="path" fill="currentColor" />
  </svg>
</template>
