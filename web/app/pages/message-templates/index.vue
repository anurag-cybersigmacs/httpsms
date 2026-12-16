<script setup lang="ts">
import {
  mdiArrowLeft,
  mdiPlus,
  mdiDelete,
  mdiPencil,
  mdiFileDocumentEditOutline,
  mdiBookOpenVariant,
} from '@mdi/js'
import { ErrorMessages, getErrorMessages } from '~/utils/errors'
import { getApiErrorMessage } from '~/utils/api-error'
import type { EntitiesMessageTemplateWithVariables } from '~~/shared/types/api'

definePageMeta({
  middleware: ['auth'],
})

useHead({
  title: 'Message Templates - SigmaMsg',
})

const config = useRuntimeConfig()
const authStore = useAuthStore()
const notificationsStore = useNotificationsStore()
const { formatTimestamp } = useFilters()
const { useApi } = useApiComposable()

const loading = ref(true)
const saving = ref(false)
const templates = ref<EntitiesMessageTemplateWithVariables[]>([])
const errorMessages = ref(new ErrorMessages())

const showFormDialog = ref(false)
const showDeleteDialog = ref(false)
const activeTemplate = ref<EntitiesMessageTemplateWithVariables | null>(null)
const form = ref({ id: null as string | null, name: '', content: '' })

const variablePattern = /\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}/g

function variablesOf(content: string): string[] {
  const names = new Set<string>()
  for (const match of content.matchAll(variablePattern)) {
    names.add(match[1]!)
  }
  return [...names].sort()
}

const formVariables = computed(() => variablesOf(form.value.content))

const apiBaseUrl = computed(() =>
  String(config.public.apiBaseUrl).replace(/\/$/, ''),
)

const exampleBody = computed(() => {
  const variables: Record<string, string> = {}
  formVariables.value.forEach((name) => {
    variables[name] = '...'
  })
  return JSON.stringify(
    {
      to: '+971500000000',
      template: form.value.name || 'order-shipped',
      variables,
    },
    null,
    2,
  )
})

function highlight(
  content: string,
): Array<{ text: string; variable: boolean }> {
  const parts: Array<{ text: string; variable: boolean }> = []
  let last = 0
  for (const match of content.matchAll(variablePattern)) {
    const start = match.index ?? 0
    if (start > last) {
      parts.push({ text: content.slice(last, start), variable: false })
    }
    parts.push({ text: match[0], variable: true })
    last = start + match[0].length
  }
  if (last < content.length) {
    parts.push({ text: content.slice(last), variable: false })
  }
  return parts
}

async function loadTemplates() {
  loading.value = true
  try {
    const api = useApi()
    const response = await api<{
      data: EntitiesMessageTemplateWithVariables[]
    }>('/v1/templates')
    templates.value = response.data ?? []
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to load your templates'),
      type: 'error',
    })
  } finally {
    loading.value = false
  }
}

function openCreate() {
  errorMessages.value = new ErrorMessages()
  form.value = {
    id: null,
    name: '',
    content: 'Hi {{name}}, your order {{order_id}} has shipped.',
  }
  showFormDialog.value = true
}

function openEdit(template: EntitiesMessageTemplateWithVariables) {
  errorMessages.value = new ErrorMessages()
  form.value = {
    id: template.id,
    name: template.name,
    content: template.content,
  }
  showFormDialog.value = true
}

async function saveTemplate() {
  errorMessages.value = new ErrorMessages()
  saving.value = true
  try {
    const api = useApi()
    const body = {
      name: form.value.name.trim(),
      content: form.value.content,
    }
    if (form.value.id) {
      await api(`/v1/templates/${form.value.id}`, { method: 'PUT', body })
    } else {
      await api('/v1/templates', { method: 'POST', body })
    }
    notificationsStore.addNotification({
      message: `The template ${body.name} has been saved`,
      type: 'success',
    })
    showFormDialog.value = false
    await loadTemplates()
  } catch (error: unknown) {
    errorMessages.value = getErrorMessages(error)
    if (errorMessages.value.size() === 0) {
      notificationsStore.addNotification({
        message: getApiErrorMessage(error, 'Failed to save the template'),
        type: 'error',
      })
    }
  } finally {
    saving.value = false
  }
}

function confirmDelete(template: EntitiesMessageTemplateWithVariables) {
  activeTemplate.value = template
  showDeleteDialog.value = true
}

async function deleteTemplate() {
  if (!activeTemplate.value) return
  saving.value = true
  try {
    const api = useApi()
    await api(`/v1/templates/${activeTemplate.value.id}`, { method: 'DELETE' })
    notificationsStore.addNotification({
      message: `The template ${activeTemplate.value.name} has been deleted`,
      type: 'success',
    })
    showDeleteDialog.value = false
    await loadTemplates()
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to delete the template'),
      type: 'error',
    })
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await authStore.loadUser()
  await loadTemplates()
})
</script>

<template>
  <VContainer fluid class="px-0 pt-0">
    <div class="w-100 h-100">
      <VAppBar>
        <VBtn icon to="/threads" aria-label="Back to messages">
          <VIcon :icon="mdiArrowLeft" />
        </VBtn>
        <VToolbarTitle>Message Templates</VToolbarTitle>
        <VProgressLinear
          color="primary"
          :active="loading || saving"
          :indeterminate="loading || saving"
          absolute
          location="bottom"
        />
      </VAppBar>
      <VContainer class="pt-0">
        <VRow>
          <VCol cols="12" lg="10" offset-lg="1" xl="8" offset-xl="2">
            <div class="d-flex align-center flex-wrap ga-3 mt-3 mb-2">
              <h5 class="text-md-display-small text-title-large my-0">
                Message Templates
              </h5>
              <VBtn color="primary" :disabled="loading" @click="openCreate">
                <VIcon start :icon="mdiPlus" />
                New template
              </VBtn>
              <VSpacer />
              <VBtn variant="tonal" to="/docs#templates">
                <VIcon start :icon="mdiBookOpenVariant" />
                How templates work
              </VBtn>
            </div>
            <p class="text-medium-emphasis mb-6 templates__intro">
              Keep the text of your messages here instead of in your code. Your
              app sends the template name and the values, for example
              <code v-pre
                >{"template": "order-shipped", "variables": {"name":
                "Asha"}}</code
              >, and SigmaMsg fills in every <code v-pre>{{ variable }}</code>.
            </p>

            <VSkeletonLoader
              v-if="loading && templates.length === 0"
              type="table-heading, table-row@3"
            />

            <VCard
              v-else-if="templates.length === 0"
              variant="outlined"
              class="pa-8 text-center"
            >
              <VIcon
                :icon="mdiFileDocumentEditOutline"
                size="48"
                color="primary"
              />
              <h6 class="text-title-large mt-4 mb-2">No templates yet</h6>
              <p class="text-medium-emphasis mx-auto mb-6 templates__empty">
                Create templates like <b>order-shipped</b> or
                <b>login-code</b> and send them from any project.
              </p>
              <VBtn color="primary" size="large" @click="openCreate">
                <VIcon start :icon="mdiPlus" />
                Create your first template
              </VBtn>
            </VCard>

            <VTable v-else class="templates__table" density="comfortable">
              <thead>
                <tr class="text-uppercase text-medium-emphasis">
                  <th class="text-left">Name</th>
                  <th class="text-left">Message</th>
                  <th class="text-left d-none d-md-table-cell">Updated</th>
                  <th class="text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="template in templates" :key="template.id">
                  <td class="text-no-wrap">
                    <code class="templates__name">{{ template.name }}</code>
                  </td>
                  <td class="py-3">
                    <div class="templates__content">
                      <template
                        v-for="(part, index) in highlight(template.content)"
                        :key="index"
                      >
                        <span
                          v-if="part.variable"
                          class="templates__variable"
                          >{{ part.text }}</span
                        >
                        <span v-else>{{ part.text }}</span>
                      </template>
                    </div>
                  </td>
                  <td class="text-no-wrap d-none d-md-table-cell">
                    {{ formatTimestamp(template.updated_at) }}
                  </td>
                  <td class="text-right text-no-wrap">
                    <VBtn
                      icon
                      size="small"
                      variant="text"
                      :aria-label="`Edit ${template.name}`"
                      @click="openEdit(template)"
                    >
                      <VIcon :icon="mdiPencil" />
                    </VBtn>
                    <VBtn
                      icon
                      size="small"
                      variant="text"
                      color="error"
                      :aria-label="`Delete ${template.name}`"
                      @click="confirmDelete(template)"
                    >
                      <VIcon :icon="mdiDelete" />
                    </VBtn>
                  </td>
                </tr>
              </tbody>
            </VTable>
          </VCol>
        </VRow>
      </VContainer>
    </div>

    <VDialog
      v-model="showFormDialog"
      max-width="720"
      opacity="0.9"
      scrollable
      :persistent="saving"
    >
      <VCard>
        <VCardTitle class="pt-5 px-6">
          {{ form.id ? 'Edit template' : 'New template' }}
        </VCardTitle>
        <VCardText class="px-6">
          <VForm @submit.prevent="saveTemplate">
            <VTextField
              v-model="form.name"
              variant="outlined"
              label="Name"
              placeholder="order-shipped"
              persistent-placeholder
              autofocus
              :disabled="saving"
              hint="Lowercase letters, numbers, dots, dashes and underscores"
              persistent-hint
              :error-messages="errorMessages.get('name')"
            />
            <VTextarea
              v-model="form.content"
              variant="outlined"
              label="Message"
              class="mt-4"
              rows="4"
              auto-grow
              counter="2048"
              :disabled="saving"
              :error-messages="errorMessages.get('content')"
            />
            <div class="d-flex align-center flex-wrap ga-2 mt-1">
              <span class="text-label-medium text-medium-emphasis"
                >Variables</span
              >
              <VChip
                v-for="name in formVariables"
                :key="name"
                size="small"
                color="primary"
                variant="tonal"
              >
                {{ name }}
              </VChip>
              <span
                v-if="formVariables.length === 0"
                class="text-body-small text-medium-emphasis"
                >Add a value with <span v-pre>{{ name }}</span></span
              >
            </div>
            <div class="text-label-large mt-6 mb-2">
              Send it with POST {{ apiBaseUrl }}/v1/messages/send
            </div>
            <pre class="templates__snippet"><code>{{ exampleBody }}</code></pre>
          </VForm>
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <LoadingButton
            color="primary"
            :loading="saving"
            @click="saveTemplate"
          >
            {{ form.id ? 'Save changes' : 'Create template' }}
          </LoadingButton>
          <VSpacer />
          <VBtn
            variant="text"
            :disabled="saving"
            @click="showFormDialog = false"
          >
            Cancel
          </VBtn>
        </VCardActions>
      </VCard>
    </VDialog>

    <VDialog v-model="showDeleteDialog" max-width="560" opacity="0.9">
      <VCard>
        <VCardTitle class="text-h5 text-break pt-5 px-6">
          Delete the template {{ activeTemplate?.name }}?
        </VCardTitle>
        <VCardText class="text-medium-emphasis px-6">
          Apps which still send this template name will get an error.
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <VBtn
            color="error"
            variant="flat"
            :loading="saving"
            @click="deleteTemplate"
          >
            <VIcon start :icon="mdiDelete" />
            Delete template
          </VBtn>
          <VSpacer />
          <VBtn variant="text" @click="showDeleteDialog = false">Cancel</VBtn>
        </VCardActions>
      </VCard>
    </VDialog>
  </VContainer>
</template>

<style scoped lang="scss">
.templates__intro {
  max-width: 760px;
}

.templates__empty {
  max-width: 460px;
}

.templates__table tbody tr:hover {
  background-color: transparent !important;
}

.templates__name,
.templates__snippet {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace;
}

.templates__name {
  font-size: 13px;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(var(--v-theme-on-surface), 0.08);
}

.templates__content {
  max-width: 520px;
  white-space: pre-wrap;
  word-break: break-word;
}

.templates__variable {
  padding: 0 4px;
  border-radius: 4px;
  color: rgb(var(--v-theme-primary));
  background: rgba(var(--v-theme-primary), 0.14);
}

.templates__snippet {
  margin: 0;
  padding: 14px 16px;
  border-radius: 8px;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.6;
  background: rgba(var(--v-theme-on-surface), 0.06);
}
</style>
