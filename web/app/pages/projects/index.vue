<script setup lang="ts">
import {
  mdiArrowLeft,
  mdiPlus,
  mdiDelete,
  mdiPencil,
  mdiKeyChange,
  mdiKeyVariant,
  mdiShieldLockOutline,
  mdiBookOpenVariant,
  mdiAlertOutline,
  mdiCellphone,
  mdiIpNetworkOutline,
  mdiSpeedometer,
  mdiClockOutline,
  mdiChartBar,
  mdiDotsVertical,
} from '@mdi/js'
import { ErrorMessages, getErrorMessages } from '~/utils/errors'
import { getApiErrorMessage } from '~/utils/api-error'
import type {
  EntitiesProjectWithAPIKey,
  ServicesProjectWithUsage,
} from '~~/shared/types/api'

definePageMeta({
  middleware: ['auth'],
})

useHead({
  title: 'Projects - SigmaMsg',
})

interface ProjectForm {
  id: string | null
  name: string
  scope: 'send' | 'full'
  phone_numbers: string[]
  allowed_ips: string[]
  rate_limit_per_minute: number | string
  daily_limit: number | string
  is_active: boolean
}

const config = useRuntimeConfig()
const authStore = useAuthStore()
const phonesStore = usePhonesStore()
const notificationsStore = useNotificationsStore()
const { formatPhoneNumber, humanizeTime, formatTimestamp } = useFilters()
const { useApi } = useApiComposable()

const loading = ref(true)
const saving = ref(false)
const projects = ref<ServicesProjectWithUsage[]>([])
const errorMessages = ref(new ErrorMessages())

const showFormDialog = ref(false)
const showKeyDialog = ref(false)
const showRotateDialog = ref(false)
const showDeleteDialog = ref(false)
const activeProject = ref<ServicesProjectWithUsage | null>(null)
const newKey = ref<EntitiesProjectWithAPIKey | null>(null)

const emptyForm = (): ProjectForm => ({
  id: null,
  name: '',
  scope: 'send',
  phone_numbers: [],
  allowed_ips: [],
  rate_limit_per_minute: 0,
  daily_limit: 0,
  is_active: true,
})
const form = ref<ProjectForm>(emptyForm())

const apiBaseUrl = computed(() =>
  String(config.public.apiBaseUrl).replace(/\/$/, ''),
)

const phoneOptions = computed(() =>
  phonesStore.phones.map((phone) => ({
    title: formatPhoneNumber(phone.phone_number),
    value: phone.phone_number,
  })),
)

const curlSnippet = computed(() => {
  const key = newKey.value?.api_key ?? 'sk_your_project_key'
  return [
    `curl -X POST "${apiBaseUrl.value}/v1/messages/send" \\`,
    `  -H "x-api-key: ${key}" \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -d '{"to": "+971500000000", "content": "Hello from SigmaMsg"}'`,
  ].join('\n')
})

function toNumber(value: number | string): number {
  const parsed = parseInt(String(value), 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
}

function scopeLabel(scope: string): string {
  return scope === 'full' ? 'Full access' : 'Send only'
}

async function loadProjects() {
  loading.value = true
  try {
    const api = useApi()
    const response = await api<{ data: ServicesProjectWithUsage[] }>(
      '/v1/projects',
    )
    projects.value = response.data ?? []
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to load your projects'),
      type: 'error',
    })
  } finally {
    loading.value = false
  }
}

function openCreate() {
  errorMessages.value = new ErrorMessages()
  form.value = emptyForm()
  showFormDialog.value = true
}

function openEdit(project: ServicesProjectWithUsage) {
  errorMessages.value = new ErrorMessages()
  form.value = {
    id: project.id,
    name: project.name,
    scope: project.scope === 'full' ? 'full' : 'send',
    phone_numbers: [...(project.phone_numbers ?? [])],
    allowed_ips: [...(project.allowed_ips ?? [])],
    rate_limit_per_minute: project.rate_limit_per_minute,
    daily_limit: project.daily_limit,
    is_active: project.is_active,
  }
  showFormDialog.value = true
}

function payload(isActive: boolean) {
  return {
    name: form.value.name.trim(),
    scope: form.value.scope,
    phone_numbers: form.value.phone_numbers,
    allowed_ips: form.value.allowed_ips
      .map((ip) => ip.trim())
      .filter((ip) => ip.length > 0),
    rate_limit_per_minute: toNumber(form.value.rate_limit_per_minute),
    daily_limit: toNumber(form.value.daily_limit),
    is_active: isActive,
  }
}

async function saveProject() {
  errorMessages.value = new ErrorMessages()
  saving.value = true
  try {
    const api = useApi()
    if (form.value.id) {
      await api(`/v1/projects/${form.value.id}`, {
        method: 'PUT',
        body: payload(form.value.is_active),
      })
      notificationsStore.addNotification({
        message: 'The project has been updated',
        type: 'success',
      })
    } else {
      const response = await api<{ data: EntitiesProjectWithAPIKey }>(
        '/v1/projects',
        { method: 'POST', body: payload(true) },
      )
      newKey.value = response.data
      showKeyDialog.value = true
    }
    showFormDialog.value = false
    await loadProjects()
  } catch (error: unknown) {
    errorMessages.value = getErrorMessages(error)
    if (errorMessages.value.size() === 0) {
      notificationsStore.addNotification({
        message: getApiErrorMessage(error, 'Failed to save the project'),
        type: 'error',
      })
    }
  } finally {
    saving.value = false
  }
}

async function setActive(project: ServicesProjectWithUsage, active: boolean) {
  saving.value = true
  try {
    const api = useApi()
    await api(`/v1/projects/${project.id}`, {
      method: 'PUT',
      body: {
        name: project.name,
        scope: project.scope,
        phone_numbers: project.phone_numbers ?? [],
        allowed_ips: project.allowed_ips ?? [],
        rate_limit_per_minute: project.rate_limit_per_minute,
        daily_limit: project.daily_limit,
        is_active: active,
      },
    })
    notificationsStore.addNotification({
      message: active
        ? `The API key of ${project.name} works again`
        : `The API key of ${project.name} has been disabled`,
      type: 'success',
    })
    await loadProjects()
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to update the project'),
      type: 'error',
    })
  } finally {
    saving.value = false
  }
}

function confirmRotate(project: ServicesProjectWithUsage) {
  activeProject.value = project
  showRotateDialog.value = true
}

async function rotateKey() {
  if (!activeProject.value) return
  saving.value = true
  try {
    const api = useApi()
    const response = await api<{ data: EntitiesProjectWithAPIKey }>(
      `/v1/projects/${activeProject.value.id}/rotate-key`,
      { method: 'POST' },
    )
    showRotateDialog.value = false
    newKey.value = response.data
    showKeyDialog.value = true
    await loadProjects()
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to create a new API key'),
      type: 'error',
    })
  } finally {
    saving.value = false
  }
}

function confirmDelete(project: ServicesProjectWithUsage) {
  activeProject.value = project
  showDeleteDialog.value = true
}

async function deleteProject() {
  if (!activeProject.value) return
  saving.value = true
  try {
    const api = useApi()
    await api(`/v1/projects/${activeProject.value.id}`, { method: 'DELETE' })
    notificationsStore.addNotification({
      message: `${activeProject.value.name} has been deleted`,
      type: 'success',
    })
    showDeleteDialog.value = false
    await loadProjects()
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to delete the project'),
      type: 'error',
    })
  } finally {
    saving.value = false
  }
}

function closeKeyDialog() {
  showKeyDialog.value = false
  newKey.value = null
}

function dailyUsage(project: ServicesProjectWithUsage): number {
  if (!project.daily_limit) return 0
  return Math.min(100, (project.messages_today / project.daily_limit) * 100)
}

onMounted(async () => {
  await authStore.loadUser()
  await Promise.all([phonesStore.loadPhones(), loadProjects()])
})
</script>

<template>
  <VContainer fluid class="px-0 pt-0">
    <div class="w-100 h-100">
      <VAppBar>
        <VBtn icon to="/threads" aria-label="Back to messages">
          <VIcon :icon="mdiArrowLeft" />
        </VBtn>
        <VToolbarTitle>Projects</VToolbarTitle>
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
                Projects
              </h5>
              <VBtn color="primary" :disabled="loading" @click="openCreate">
                <VIcon start :icon="mdiPlus" />
                New project
              </VBtn>
              <VSpacer />
              <VBtn variant="tonal" to="/reports">
                <VIcon start :icon="mdiChartBar" />
                Reports
              </VBtn>
              <VBtn variant="tonal" to="/docs">
                <VIcon start :icon="mdiBookOpenVariant" />
                API docs
              </VBtn>
            </div>
            <p class="text-medium-emphasis mb-6 projects__intro">
              Create one project for every app or website that sends SMS. Each
              project gets its own API key. Your app only sends
              <code>to</code> and <code>content</code>: SigmaMsg picks an online
              phone, spreads the messages over your phones and moves a message
              to another phone when one fails.
            </p>

            <template v-if="loading && projects.length === 0">
              <VRow>
                <VCol v-for="n in 2" :key="n" cols="12" md="6">
                  <VSkeletonLoader type="article, actions" />
                </VCol>
              </VRow>
            </template>

            <VCard
              v-else-if="projects.length === 0"
              variant="outlined"
              class="projects__empty pa-8 text-center"
            >
              <VIcon :icon="mdiKeyVariant" size="48" color="primary" />
              <h6 class="text-title-large mt-4 mb-2">No projects yet</h6>
              <p class="text-medium-emphasis mx-auto mb-6">
                Create a project for your online store, CRM or login page and
                use its API key to send SMS from that app.
              </p>
              <VBtn color="primary" size="large" @click="openCreate">
                <VIcon start :icon="mdiPlus" />
                Create your first project
              </VBtn>
            </VCard>

            <VRow v-else>
              <VCol
                v-for="project in projects"
                :key="project.id"
                cols="12"
                md="6"
              >
                <VCard
                  variant="outlined"
                  class="projects__card h-100 d-flex flex-column"
                  :class="{ 'projects__card--disabled': !project.is_active }"
                >
                  <VCardItem>
                    <template #append>
                      <VMenu>
                        <template #activator="{ props: menuProps }">
                          <VBtn
                            v-bind="menuProps"
                            icon
                            variant="text"
                            size="small"
                            :aria-label="`Actions for ${project.name}`"
                          >
                            <VIcon :icon="mdiDotsVertical" />
                          </VBtn>
                        </template>
                        <VList density="compact">
                          <VListItem @click="openEdit(project)">
                            <template #prepend>
                              <VIcon :icon="mdiPencil" />
                            </template>
                            <VListItemTitle>Edit</VListItemTitle>
                          </VListItem>
                          <VListItem @click="confirmRotate(project)">
                            <template #prepend>
                              <VIcon :icon="mdiKeyChange" />
                            </template>
                            <VListItemTitle>New API key</VListItemTitle>
                          </VListItem>
                          <VListItem
                            base-color="error"
                            @click="confirmDelete(project)"
                          >
                            <template #prepend>
                              <VIcon :icon="mdiDelete" />
                            </template>
                            <VListItemTitle>Delete</VListItemTitle>
                          </VListItem>
                        </VList>
                      </VMenu>
                    </template>
                    <VCardTitle class="d-flex align-center flex-wrap ga-2">
                      <span class="text-truncate">{{ project.name }}</span>
                    </VCardTitle>
                    <VCardSubtitle class="d-flex flex-wrap ga-2 mt-1">
                      <VChip
                        size="small"
                        :color="project.is_active ? 'success' : undefined"
                        variant="tonal"
                      >
                        {{ project.is_active ? 'Active' : 'Disabled' }}
                      </VChip>
                      <VChip size="small" variant="tonal">
                        <VIcon start size="14" :icon="mdiShieldLockOutline" />
                        {{ scopeLabel(project.scope) }}
                      </VChip>
                      <code class="projects__prefix">
                        {{ project.key_prefix }}…
                      </code>
                    </VCardSubtitle>
                  </VCardItem>

                  <VCardText class="flex-grow-1 pt-2">
                    <div class="projects__stats">
                      <div>
                        <div class="text-label-medium text-medium-emphasis">
                          Today
                        </div>
                        <div class="text-title-large">
                          {{ project.messages_today }}
                          <span
                            v-if="project.daily_limit"
                            class="text-body-medium text-medium-emphasis"
                            >/ {{ project.daily_limit }}</span
                          >
                        </div>
                        <VProgressLinear
                          v-if="project.daily_limit"
                          :model-value="dailyUsage(project)"
                          :color="
                            dailyUsage(project) >= 90 ? 'error' : 'primary'
                          "
                          rounded
                          height="4"
                          class="mt-1"
                        />
                      </div>
                      <div>
                        <div class="text-label-medium text-medium-emphasis">
                          <VIcon size="14" :icon="mdiSpeedometer" /> Rate limit
                        </div>
                        <div class="text-body-large">
                          {{
                            project.rate_limit_per_minute
                              ? `${project.rate_limit_per_minute}/min`
                              : 'No limit'
                          }}
                        </div>
                      </div>
                      <div>
                        <div class="text-label-medium text-medium-emphasis">
                          <VIcon size="14" :icon="mdiClockOutline" /> Last used
                        </div>
                        <div
                          v-if="project.last_used_at"
                          class="text-body-large"
                          :title="formatTimestamp(project.last_used_at)"
                        >
                          {{ humanizeTime(project.last_used_at) }} ago
                        </div>
                        <div
                          v-else
                          class="text-body-large text-medium-emphasis"
                        >
                          Never
                        </div>
                        <div
                          v-if="project.last_used_ip"
                          class="text-body-small text-medium-emphasis"
                        >
                          from {{ project.last_used_ip }}
                        </div>
                      </div>
                    </div>

                    <VDivider class="my-4" />

                    <div class="d-flex align-start ga-3 mb-3">
                      <VIcon
                        :icon="mdiCellphone"
                        size="18"
                        class="mt-1 text-medium-emphasis"
                      />
                      <div>
                        <div class="text-label-medium text-medium-emphasis">
                          Phones
                        </div>
                        <div
                          v-if="project.phone_numbers?.length"
                          class="d-flex flex-wrap ga-1 mt-1"
                        >
                          <VChip
                            v-for="number in project.phone_numbers"
                            :key="number"
                            size="small"
                          >
                            {{ formatPhoneNumber(number) }}
                          </VChip>
                        </div>
                        <div v-else class="text-body-medium">
                          All phones on your account
                        </div>
                      </div>
                    </div>
                    <div class="d-flex align-start ga-3">
                      <VIcon
                        :icon="mdiIpNetworkOutline"
                        size="18"
                        class="mt-1 text-medium-emphasis"
                      />
                      <div>
                        <div class="text-label-medium text-medium-emphasis">
                          Allowed IP addresses
                        </div>
                        <div
                          v-if="project.allowed_ips?.length"
                          class="d-flex flex-wrap ga-1 mt-1"
                        >
                          <VChip
                            v-for="ip in project.allowed_ips"
                            :key="ip"
                            size="small"
                            class="projects__mono"
                          >
                            {{ ip }}
                          </VChip>
                        </div>
                        <div v-else class="text-body-medium">
                          Any IP address
                        </div>
                      </div>
                    </div>
                  </VCardText>

                  <VCardActions class="px-4 pb-4">
                    <VBtn variant="tonal" @click="openEdit(project)">
                      <VIcon start :icon="mdiPencil" />
                      Edit
                    </VBtn>
                    <VSpacer />
                    <VSwitch
                      :model-value="project.is_active"
                      color="success"
                      density="compact"
                      hide-details
                      inset
                      :disabled="saving"
                      :label="
                        project.is_active ? 'Key enabled' : 'Key disabled'
                      "
                      @update:model-value="
                        (value) => setActive(project, Boolean(value))
                      "
                    />
                  </VCardActions>
                </VCard>
              </VCol>
            </VRow>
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
          {{ form.id ? 'Edit project' : 'New project' }}
        </VCardTitle>
        <VCardText class="px-6">
          <VForm @submit.prevent="saveProject">
            <VTextField
              v-model="form.name"
              variant="outlined"
              label="Name"
              placeholder="Online store"
              persistent-placeholder
              autofocus
              :disabled="saving"
              :error-messages="errorMessages.get('name')"
            />

            <div class="text-label-large mt-2 mb-2">Access</div>
            <VRadioGroup
              v-model="form.scope"
              :disabled="saving"
              :error-messages="errorMessages.get('scope')"
              class="projects__scopes"
            >
              <VRadio value="send">
                <template #label>
                  <div>
                    <div class="font-weight-medium">
                      Send only
                      <VChip size="x-small" color="primary" class="ml-1"
                        >Recommended</VChip
                      >
                    </div>
                    <div class="text-body-small text-medium-emphasis">
                      Send messages and OTP codes, list templates and read the
                      status and report of this project's messages.
                    </div>
                  </div>
                </template>
              </VRadio>
              <VRadio value="full" class="mt-2">
                <template #label>
                  <div>
                    <div class="font-weight-medium">Full access</div>
                    <div class="text-body-small text-medium-emphasis">
                      Everything in the API except your account, billing and
                      projects.
                    </div>
                  </div>
                </template>
              </VRadio>
            </VRadioGroup>

            <VSelect
              v-model="form.phone_numbers"
              :items="phoneOptions"
              label="Phones"
              placeholder="All phones on your account"
              persistent-placeholder
              multiple
              chips
              closable-chips
              variant="outlined"
              class="mt-2"
              :disabled="saving"
              hint="The project sends only from these phones. Leave it empty to use every phone."
              persistent-hint
              :error-messages="errorMessages.get('phone_numbers')"
            />

            <VCombobox
              v-model="form.allowed_ips"
              label="Allowed IP addresses"
              placeholder="Any IP address"
              persistent-placeholder
              multiple
              chips
              closable-chips
              variant="outlined"
              class="mt-5"
              :disabled="saving"
              hint="Only your servers can use the key. Type an IP or a range like 10.0.0.0/24 and press Enter."
              persistent-hint
              :error-messages="errorMessages.get('allowed_ips')"
            />

            <VRow class="mt-3">
              <VCol cols="12" sm="6">
                <VTextField
                  v-model="form.rate_limit_per_minute"
                  type="number"
                  min="0"
                  variant="outlined"
                  label="Messages per minute"
                  suffix="/min"
                  :disabled="saving"
                  hint="0 means no limit"
                  persistent-hint
                  :error-messages="errorMessages.get('rate_limit_per_minute')"
                />
              </VCol>
              <VCol cols="12" sm="6">
                <VTextField
                  v-model="form.daily_limit"
                  type="number"
                  min="0"
                  variant="outlined"
                  label="Messages per day"
                  suffix="/day"
                  :disabled="saving"
                  hint="0 means no limit"
                  persistent-hint
                  :error-messages="errorMessages.get('daily_limit')"
                />
              </VCol>
            </VRow>

            <VSwitch
              v-if="form.id"
              v-model="form.is_active"
              color="success"
              inset
              class="mt-4"
              :disabled="saving"
              :label="
                form.is_active
                  ? 'The API key is enabled'
                  : 'The API key is disabled'
              "
              hide-details
            />
          </VForm>
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <LoadingButton color="primary" :loading="saving" @click="saveProject">
            {{ form.id ? 'Save changes' : 'Create project' }}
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

    <VDialog v-model="showKeyDialog" max-width="720" opacity="0.9" persistent>
      <VCard v-if="newKey">
        <VCardTitle class="pt-5 px-6">API key for {{ newKey.name }}</VCardTitle>
        <VCardText class="px-6">
          <VAlert
            type="warning"
            variant="tonal"
            :icon="mdiAlertOutline"
            class="mb-4"
          >
            Copy the key now and keep it on your server. It is shown only once.
            Never put it in a website or a mobile app.
          </VAlert>
          <VTextField
            :model-value="newKey.api_key"
            readonly
            variant="outlined"
            label="API key"
            class="projects__mono"
            hide-details
          />
          <div class="d-flex mt-3">
            <CopyButton
              :value="newKey.api_key"
              color="primary"
              copy-text="Copy API key"
              notification-text="API key copied"
            />
          </div>
          <div class="text-label-large mt-6 mb-2">Send your first SMS</div>
          <pre class="projects__snippet"><code>{{ curlSnippet }}</code></pre>
          <p class="text-body-small text-medium-emphasis mt-2">
            The SDKs for Node.js, Python, PHP and Java are on the
            <NuxtLink to="/docs#sdks">API docs page</NuxtLink>.
          </p>
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <CopyButton :value="curlSnippet" copy-text="Copy command" />
          <VSpacer />
          <VBtn color="primary" variant="flat" @click="closeKeyDialog">
            I saved the key
          </VBtn>
        </VCardActions>
      </VCard>
    </VDialog>

    <VDialog v-model="showRotateDialog" max-width="560" opacity="0.9">
      <VCard>
        <VCardTitle class="text-h5 text-break pt-5 px-6">
          Create a new API key for {{ activeProject?.name }}?
        </VCardTitle>
        <VCardText class="text-medium-emphasis px-6">
          The current key stops working right away. Update your app with the new
          key after you create it.
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <VBtn
            color="warning"
            variant="flat"
            :loading="saving"
            @click="rotateKey"
          >
            <VIcon start :icon="mdiKeyChange" />
            Create new key
          </VBtn>
          <VSpacer />
          <VBtn variant="text" @click="showRotateDialog = false">Cancel</VBtn>
        </VCardActions>
      </VCard>
    </VDialog>

    <VDialog v-model="showDeleteDialog" max-width="560" opacity="0.9">
      <VCard>
        <VCardTitle class="text-h5 text-break pt-5 px-6">
          Delete {{ activeProject?.name }}?
        </VCardTitle>
        <VCardText class="text-medium-emphasis px-6">
          The API key stops working right away. Messages which were already sent
          stay in your account.
        </VCardText>
        <VCardActions class="px-6 pb-5">
          <VBtn
            color="error"
            variant="flat"
            :loading="saving"
            @click="deleteProject"
          >
            <VIcon start :icon="mdiDelete" />
            Delete project
          </VBtn>
          <VSpacer />
          <VBtn variant="text" @click="showDeleteDialog = false">Cancel</VBtn>
        </VCardActions>
      </VCard>
    </VDialog>
  </VContainer>
</template>

<style scoped lang="scss">
.projects__intro {
  max-width: 760px;
}

.projects__empty p {
  max-width: 460px;
}

.projects__card {
  transition: border-color 0.2s ease;

  &:hover {
    border-color: rgba(var(--v-theme-primary), 0.6);
  }
}

.projects__card--disabled {
  opacity: 0.7;
}

.projects__stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.projects__prefix,
.projects__mono {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace;
}

.projects__prefix {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(var(--v-theme-on-surface), 0.08);
}

.projects__snippet {
  margin: 0;
  padding: 14px 16px;
  border-radius: 8px;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.6;
  background: rgba(var(--v-theme-on-surface), 0.06);
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace;
}

@media (max-width: 599px) {
  .projects__stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
