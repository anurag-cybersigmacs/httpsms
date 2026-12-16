<script setup lang="ts">
import { mdiMagnify, mdiChevronDown, mdiAlertCircleOutline } from '@mdi/js'

interface SwaggerSchema {
  $ref?: string
  type?: string
  items?: SwaggerSchema
  properties?: Record<string, SwaggerSchema>
  required?: string[]
  description?: string
  example?: unknown
  enum?: unknown[]
  allOf?: SwaggerSchema[]
}

interface SwaggerParameter {
  name: string
  in: string
  required?: boolean
  type?: string
  description?: string
  schema?: SwaggerSchema
  items?: SwaggerSchema
}

interface SwaggerOperation {
  summary?: string
  description?: string
  tags?: string[]
  parameters?: SwaggerParameter[]
  responses?: Record<string, { description?: string; schema?: SwaggerSchema }>
}

interface SwaggerDocument {
  basePath?: string
  paths: Record<string, Record<string, SwaggerOperation>>
  definitions?: Record<string, SwaggerSchema>
}

interface Field {
  name: string
  type: string
  required: boolean
  description: string
  example: string
}

interface Endpoint {
  id: string
  method: string
  path: string
  summary: string
  description: string
  tag: string
  parameters: Field[]
  body: Field[]
  responses: Array<{ code: string; description: string }>
}

const props = defineProps<{ apiBase: string }>()

// The groups an app developer needs first. Every other group follows in
// alphabetical order.
const TAG_ORDER = [
  'Messages',
  'BulkSMS',
  'OTP',
  'Templates',
  'Projects',
  'Reports',
  'Webhooks',
  'Phones',
  'MessageThreads',
  'Contacts',
  'Heartbeats',
  'SendSchedules',
  'PhoneAPIKeys',
]
const HIDDEN_TAGS = new Set(['Billing', 'Lemonsqueezy'])

const loading = ref(true)
const failed = ref(false)
const spec = ref<SwaggerDocument | null>(null)
const search = ref('')

function refName(ref: string): string {
  return ref.split('/').pop() ?? ref
}

function prettyName(name: string): string {
  return name.replace(/^(requests|responses|entities|services)\./, '')
}

function resolve(schema?: SwaggerSchema): SwaggerSchema | undefined {
  if (!schema) return undefined
  if (schema.$ref) {
    return spec.value?.definitions?.[refName(schema.$ref)]
  }
  if (schema.allOf?.length) {
    return resolve(schema.allOf[0])
  }
  return schema
}

function typeOf(schema?: SwaggerSchema | SwaggerParameter): string {
  if (!schema) return ''
  if ('$ref' in schema && schema.$ref) return prettyName(refName(schema.$ref))
  if ('schema' in schema && schema.schema) return typeOf(schema.schema)
  if (schema.type === 'array') return `${typeOf(schema.items) || 'any'}[]`
  if ('allOf' in schema && schema.allOf?.length) return typeOf(schema.allOf[0])
  return schema.type ?? 'object'
}

function exampleOf(schema?: SwaggerSchema): string {
  if (!schema || schema.example === undefined) return ''
  return typeof schema.example === 'string'
    ? schema.example
    : JSON.stringify(schema.example)
}

function bodyFields(schema?: SwaggerSchema): Field[] {
  const resolved = resolve(schema)
  if (!resolved?.properties) return []
  const required = new Set(resolved.required ?? [])
  return Object.entries(resolved.properties).map(([name, property]) => ({
    name,
    type: typeOf(property),
    required: required.has(name),
    description: property.description ?? resolve(property)?.description ?? '',
    example: exampleOf(property),
  }))
}

const endpoints = computed<Endpoint[]>(() => {
  const doc = spec.value
  if (!doc) return []
  const list: Endpoint[] = []
  for (const [path, methods] of Object.entries(doc.paths)) {
    for (const [method, operation] of Object.entries(methods)) {
      const tag = operation.tags?.[0] ?? 'Other'
      if (HIDDEN_TAGS.has(tag)) continue
      const parameters: Field[] = []
      let body: Field[] = []
      for (const parameter of operation.parameters ?? []) {
        if (parameter.in === 'body') {
          body = bodyFields(parameter.schema)
          continue
        }
        parameters.push({
          name: parameter.name,
          type: `${typeOf(parameter)} · ${parameter.in}`,
          required: Boolean(parameter.required),
          description: parameter.description ?? '',
          example: '',
        })
      }
      list.push({
        id: `${method}-${path}`.replace(/[^a-zA-Z0-9]+/g, '-'),
        method: method.toUpperCase(),
        path: `${doc.basePath ?? ''}${path}`,
        summary: operation.summary ?? '',
        description: operation.description ?? '',
        tag,
        parameters,
        body,
        responses: Object.entries(operation.responses ?? {}).map(
          ([code, response]) => ({
            code,
            description: response.description ?? '',
          }),
        ),
      })
    }
  }
  return list
})

const groups = computed(() => {
  const query = search.value.trim().toLowerCase()
  const byTag = new Map<string, Endpoint[]>()
  for (const endpoint of endpoints.value) {
    if (
      query &&
      !`${endpoint.method} ${endpoint.path} ${endpoint.summary} ${endpoint.tag}`
        .toLowerCase()
        .includes(query)
    ) {
      continue
    }
    const items = byTag.get(endpoint.tag) ?? []
    items.push(endpoint)
    byTag.set(endpoint.tag, items)
  }
  const rank = (tag: string) => {
    const index = TAG_ORDER.indexOf(tag)
    return index === -1 ? TAG_ORDER.length : index
  }
  return [...byTag.entries()]
    .sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b))
    .map(([tag, items]) => ({
      tag,
      label: tag.replace(/([a-z])([A-Z])/g, '$1 $2').replace('SMS', ' SMS'),
      items: items.sort((a, b) => a.path.localeCompare(b.path)),
    }))
})

const count = computed(() =>
  groups.value.reduce((total, group) => total + group.items.length, 0),
)

async function load() {
  loading.value = true
  failed.value = false
  try {
    spec.value = await $fetch<SwaggerDocument>(
      `${props.apiBase}/v1/docs/openapi.json`,
    )
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="docs-ref">
    <div class="docs-ref-toolbar">
      <label class="docs-ref-search">
        <LandingIcon :path="mdiMagnify" />
        <span class="hs-sr-only">Search the endpoints</span>
        <input
          v-model="search"
          type="search"
          placeholder="Search endpoints, for example otp or webhooks"
          autocomplete="off"
        />
      </label>
      <span v-if="!loading && !failed" class="docs-ref-count hs-mono"
        >{{ count }} endpoints</span
      >
    </div>

    <p v-if="loading" class="docs-ref-state">Loading the API reference…</p>
    <div v-else-if="failed" class="docs-ref-state is-error" role="alert">
      <LandingIcon :path="mdiAlertCircleOutline" />
      The API reference could not be loaded.
      <button type="button" class="hs-link" @click="load">Try again</button>
    </div>
    <p v-else-if="count === 0" class="docs-ref-state">
      No endpoint matches “{{ search }}”.
    </p>

    <section
      v-for="group in groups"
      :key="group.tag"
      class="docs-ref-group"
      :aria-label="group.label"
    >
      <h3 class="docs-ref-tag">{{ group.label }}</h3>
      <details
        v-for="endpoint in group.items"
        :id="`ref-${endpoint.id}`"
        :key="endpoint.id"
        class="docs-ref-endpoint"
      >
        <summary>
          <span
            class="docs-ref-method hs-mono"
            :class="`is-${endpoint.method.toLowerCase()}`"
            >{{ endpoint.method }}</span
          >
          <code class="docs-ref-path">{{ endpoint.path }}</code>
          <span class="docs-ref-summary">{{ endpoint.summary }}</span>
          <LandingIcon class="docs-ref-chevron" :path="mdiChevronDown" />
        </summary>
        <div class="docs-ref-body">
          <p v-if="endpoint.description" class="docs-ref-description">
            {{ endpoint.description }}
          </p>
          <template v-if="endpoint.parameters.length">
            <h4>Parameters</h4>
            <div class="docs-table-wrap">
              <table class="docs-table">
                <tbody>
                  <tr v-for="field in endpoint.parameters" :key="field.name">
                    <td>
                      <code>{{ field.name }}</code>
                      <span v-if="field.required" class="docs-required"
                        >required</span
                      >
                    </td>
                    <td class="hs-mono docs-type">{{ field.type }}</td>
                    <td>{{ field.description }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
          <template v-if="endpoint.body.length">
            <h4>JSON body</h4>
            <div class="docs-table-wrap">
              <table class="docs-table">
                <tbody>
                  <tr v-for="field in endpoint.body" :key="field.name">
                    <td>
                      <code>{{ field.name }}</code>
                      <span v-if="field.required" class="docs-required"
                        >required</span
                      >
                    </td>
                    <td class="hs-mono docs-type">{{ field.type }}</td>
                    <td>
                      {{ field.description }}
                      <span v-if="field.example" class="docs-example"
                        >Example: <code>{{ field.example }}</code></span
                      >
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
          <h4>Responses</h4>
          <ul class="docs-ref-responses">
            <li v-for="response in endpoint.responses" :key="response.code">
              <span
                class="docs-status hs-mono"
                :class="{ 'is-ok': response.code.startsWith('2') }"
                >{{ response.code }}</span
              >
              {{ response.description }}
            </li>
          </ul>
        </div>
      </details>
    </section>
  </div>
</template>

<style scoped lang="scss">
.docs-ref-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
}

.docs-ref-search {
  display: flex;
  flex: 1 1 320px;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 12px;
  background: var(--hs-card);
  color: var(--hs-dim);

  svg {
    width: 18px;
    height: 18px;
    flex-shrink: 0;
  }

  input {
    width: 100%;
    height: 44px;
    border: 0;
    outline: none;
    background: transparent;
    color: var(--hs-text);
    font-size: 14px;
  }

  &:focus-within {
    border-color: var(--hs-cyan);
  }
}

.docs-ref-count {
  color: var(--hs-dim);
  font-size: 12px;
}

.docs-ref-state {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--hs-muted);

  button {
    padding: 0;
    border: 0;
    background: transparent;
    font: inherit;
    cursor: pointer;
  }

  svg {
    width: 18px;
    height: 18px;
  }

  &.is-error {
    color: var(--hs-red);
  }
}

.docs-ref-group {
  margin-top: 28px;
}

.docs-ref-tag {
  margin: 0 0 10px;
  color: var(--hs-text);
  font-family: var(--hs-font-display);
  font-size: 18px;
  font-weight: 600;
}

.docs-ref-endpoint {
  margin-bottom: 8px;
  border: 1px solid var(--hs-line);
  border-radius: 12px;
  background: var(--hs-card);

  &[open] {
    border-color: var(--hs-line-strong);

    .docs-ref-chevron {
      transform: rotate(180deg);
    }
  }

  summary {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 12px;
    padding: 12px 14px;
    cursor: pointer;
    list-style: none;

    &::-webkit-details-marker {
      display: none;
    }

    &:focus-visible {
      border-radius: 12px;
      outline: 2px solid var(--hs-cyan);
    }
  }
}

.docs-ref-method {
  min-width: 58px;
  padding: 3px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 700;
  text-align: center;
  color: #0b1220;
  background: var(--hs-muted);

  &.is-get {
    background: #6aabf1;
  }

  &.is-post {
    background: var(--hs-green);
  }

  &.is-put {
    background: var(--hs-amber);
  }

  &.is-delete {
    background: var(--hs-red);
  }
}

.docs-ref-path {
  color: var(--hs-text);
  font-size: 13px;
  word-break: break-all;
}

.docs-ref-summary {
  flex: 1 1 200px;
  color: var(--hs-muted);
  font-size: 14px;
}

.docs-ref-chevron {
  width: 18px;
  height: 18px;
  margin-left: auto;
  color: var(--hs-dim);
  transition: transform 0.2s var(--hs-ease);
}

.docs-ref-body {
  padding: 4px 16px 16px;
  border-top: 1px solid var(--hs-line);

  h4 {
    margin: 16px 0 8px;
    color: var(--hs-text);
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
}

.docs-ref-description {
  margin: 12px 0 0;
  color: var(--hs-muted);
}

.docs-ref-responses {
  margin: 0;
  padding: 0;
  list-style: none;
  color: var(--hs-muted);
  font-size: 14px;

  li {
    padding: 4px 0;
  }
}

.docs-status {
  display: inline-block;
  min-width: 40px;
  margin-right: 8px;
  color: var(--hs-amber);
  font-size: 12px;
  font-weight: 700;

  &.is-ok {
    color: var(--hs-green);
  }
}
</style>
