<script setup lang="ts">
import { mdiContentCopy, mdiCheck } from '@mdi/js'

export interface DocsSample {
  id: string
  label: string
  language: string
  code: string
}

const props = withDefaults(
  defineProps<{
    samples: DocsSample[]
    title?: string
  }>(),
  { title: '' },
)

// The language picked on one block is used by every block on the page.
const preferred = useState<string>('docs-language', () => 'curl')

const current = computed(
  () =>
    props.samples.find((sample) => sample.id === preferred.value) ??
    props.samples[0]!,
)

const uid = useId()
const tabRefs = ref<HTMLButtonElement[]>([])

function select(id: string) {
  preferred.value = id
}

function onKeydown(event: KeyboardEvent, index: number) {
  if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return
  event.preventDefault()
  const step = event.key === 'ArrowRight' ? 1 : -1
  const next = (index + step + props.samples.length) % props.samples.length
  select(props.samples[next]!.id)
  tabRefs.value[next]?.focus()
}

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  try {
    await navigator.clipboard.writeText(current.value.code)
    copied.value = true
  } catch {
    copied.value = false
  }
  clearTimeout(copyTimer)
  copyTimer = setTimeout(() => (copied.value = false), 2000)
}

onBeforeUnmount(() => clearTimeout(copyTimer))
</script>

<template>
  <div class="docs-code">
    <div class="docs-code-bar">
      <span v-if="title" class="docs-code-title hs-mono">{{ title }}</span>
      <div
        v-if="samples.length > 1"
        class="docs-code-tabs"
        role="tablist"
        aria-label="Language"
      >
        <button
          v-for="(sample, index) in samples"
          :id="`${uid}-tab-${sample.id}`"
          :key="sample.id"
          ref="tabRefs"
          type="button"
          role="tab"
          class="docs-code-tab"
          :class="{ 'is-active': sample.id === current.id }"
          :aria-selected="sample.id === current.id"
          :aria-controls="`${uid}-panel`"
          :tabindex="sample.id === current.id ? 0 : -1"
          @click="select(sample.id)"
          @keydown="onKeydown($event, index)"
        >
          {{ sample.label }}
        </button>
      </div>
      <button
        type="button"
        class="docs-code-copy"
        :aria-label="copied ? 'Copied' : 'Copy code'"
        @click="copy"
      >
        <LandingIcon :path="copied ? mdiCheck : mdiContentCopy" />
        <span aria-live="polite">{{ copied ? 'Copied' : 'Copy' }}</span>
      </button>
    </div>
    <div
      :id="`${uid}-panel`"
      role="tabpanel"
      :aria-labelledby="`${uid}-tab-${current.id}`"
      class="docs-code-panel"
    >
      <LandingCodeBlock
        :key="`${current.id}-${current.code.length}`"
        :code="current.code"
        :language="current.language"
      />
    </div>
  </div>
</template>

<style scoped lang="scss">
.docs-code {
  margin: 16px 0 24px;
  overflow: hidden;
  border: 1px solid var(--hs-line-strong);
  border-radius: var(--hs-radius);
  background: #060a13;
}

.docs-code-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 44px;
  padding: 0 8px 0 14px;
  border-bottom: 1px solid var(--hs-line);
  background: rgb(255 255 255 / 2%);
}

.docs-code-title {
  color: var(--hs-dim);
  font-size: 12px;
  white-space: nowrap;
}

.docs-code-tabs {
  display: flex;
  gap: 2px;
  overflow-x: auto;
  scrollbar-width: none;
}

.docs-code-tab {
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  font-family: inherit;
  color: var(--hs-muted);
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
  transition:
    color 0.15s ease,
    background 0.15s ease;

  &:hover {
    color: var(--hs-text);
  }

  &.is-active {
    color: var(--hs-text);
    background: rgb(54 124 255 / 18%);
  }

  &:focus-visible {
    outline: 2px solid var(--hs-cyan);
    outline-offset: 1px;
  }
}

.docs-code-copy {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  font-family: inherit;
  color: var(--hs-muted);
  font-size: 12px;
  cursor: pointer;

  svg {
    width: 15px;
    height: 15px;
  }

  &:hover {
    color: var(--hs-text);
    background: rgb(255 255 255 / 6%);
  }

  &:focus-visible {
    outline: 2px solid var(--hs-cyan);
  }
}

.docs-code-panel :deep(pre) {
  margin: 0;
  padding: 16px 18px;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.65;
}
</style>
