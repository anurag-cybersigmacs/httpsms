<script setup lang="ts">
// Highlighted, read-only code. Give it a :key per snippet so a new snippet
// mounts fresh; the parent re-rendering never re-runs the highlighter.
defineProps<{
  code: string
  language: string
}>()
</script>

<template>
  <div v-highlight class="hs-code-block">
    <pre><code :class="`language-${language}`">{{ code }}</code></pre>
  </div>
</template>
