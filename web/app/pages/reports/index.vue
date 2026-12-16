<script setup lang="ts">
import {
  mdiArrowLeft,
  mdiCheckAll,
  mdiCheck,
  mdiAlertCircleOutline,
  mdiClockOutline,
  mdiInboxArrowDown,
  mdiTableLarge,
  mdiChartBar,
  mdiCircle,
} from '@mdi/js'
import { Bar } from 'vue-chartjs'
import type { ChartData, ChartOptions, ScriptableContext } from 'chart.js'
import { getApiErrorMessage } from '~/utils/api-error'
import type {
  ServicesReport,
  ServicesReportCounts,
  ServicesProjectWithUsage,
} from '~~/shared/types/api'

definePageMeta({
  middleware: ['auth'],
})

useHead({
  title: 'Reports - SigmaMsg',
})

// Colors are validated with the dataviz palette checks on the dark surface.
// Delivered and sent are two steps of one blue (confirmed and waiting for the
// delivery report); failed uses the critical status color with an icon.
const COLORS = {
  delivered: '#2370cd',
  sent: '#6aabf1',
  failed: '#dc3c3d',
  surface: '#212121',
  grid: '#303030',
  axis: '#474747',
  textSecondary: '#9c9c9c',
}

const SERIES = [
  { key: 'delivered', label: 'Delivered', color: COLORS.delivered },
  { key: 'sent', label: 'Sent, no delivery report yet', color: COLORS.sent },
  { key: 'failed', label: 'Failed or expired', color: COLORS.failed },
] as const

const authStore = useAuthStore()
const phonesStore = usePhonesStore()
const notificationsStore = useNotificationsStore()
const { formatPhoneNumber } = useFilters()
const { useApi } = useApiComposable()

const loading = ref(true)
const report = ref<ServicesReport | null>(null)
const projects = ref<ServicesProjectWithUsage[]>([])
const days = ref(30)
const projectId = ref<string | null>(null)
const owner = ref<string | null>(null)
const showTable = ref(false)

const rangeOptions = [
  { title: 'Today', value: 1 },
  { title: '7 days', value: 7 },
  { title: '30 days', value: 30 },
  { title: '90 days', value: 90 },
]

const projectOptions = computed(() =>
  projects.value.map((project) => ({ title: project.name, value: project.id })),
)
const phoneOptions = computed(() =>
  phonesStore.phones.map((phone) => ({
    title: formatPhoneNumber(phone.phone_number),
    value: phone.phone_number,
  })),
)

const numberFormat = new Intl.NumberFormat()
function formatNumber(value: number): string {
  return numberFormat.format(value)
}

function failedOf(counts: ServicesReportCounts): number {
  return counts.failed + counts.expired
}

function percent(part: number, total: number): string {
  if (!total) return '0%'
  const value = (part / total) * 100
  return `${value >= 10 || value === 0 ? Math.round(value) : value.toFixed(1)}%`
}

function deliveryRate(counts: ServicesReportCounts): number {
  const finished = counts.delivered + counts.sent + failedOf(counts)
  return finished ? ((counts.delivered + counts.sent) / finished) * 100 : 0
}

const summary = computed<ServicesReportCounts>(
  () =>
    report.value?.summary ?? {
      total: 0,
      queued: 0,
      sent: 0,
      delivered: 0,
      failed: 0,
      expired: 0,
      received: 0,
    },
)

const rangeLabel = computed(() =>
  days.value === 1 ? 'today' : `in the last ${days.value} days`,
)

const tiles = computed(() => [
  {
    label: 'Delivered',
    value: summary.value.delivered,
    note: `${percent(summary.value.delivered, summary.value.total)} of all messages`,
    icon: mdiCheckAll,
    color: COLORS.delivered,
  },
  {
    label: 'Sent, no report yet',
    value: summary.value.sent,
    note: 'The phone sent it, the network has not confirmed it',
    icon: mdiCheck,
    color: COLORS.sent,
  },
  {
    label: 'Failed or expired',
    value: failedOf(summary.value),
    note: `${formatNumber(summary.value.failed)} failed · ${formatNumber(summary.value.expired)} expired`,
    icon: mdiAlertCircleOutline,
    color: COLORS.failed,
  },
  {
    label: 'In the queue',
    value: summary.value.queued,
    note: 'Waiting for a phone to send them',
    icon: mdiClockOutline,
    color: null,
  },
  {
    label: 'Received',
    value: summary.value.received,
    note: 'Incoming messages on your phones',
    icon: mdiInboxArrowDown,
    color: null,
  },
])

function localDate(date: string): Date {
  const [year, month, day] = date.split('-').map(Number)
  return new Date(year!, month! - 1, day!)
}

function dayLabel(date: string): string {
  return localDate(date).toLocaleDateString(undefined, {
    month: 'short',
    day: 'numeric',
  })
}

const dayRows = computed(() =>
  (report.value?.days ?? []).map((day) => ({
    date: day.date,
    label: dayLabel(day.date),
    delivered: day.delivered,
    sent: day.sent,
    failed: day.failed + day.expired,
    queued: day.queued,
    total: day.total,
  })),
)

function isTopSegment(datasetIndex: number, index: number): boolean {
  const row = dayRows.value[index]
  if (!row) return false
  for (let i = SERIES.length - 1; i > datasetIndex; i--) {
    if (row[SERIES[i]!.key] > 0) return false
  }
  return true
}

function isBottomSegment(datasetIndex: number, index: number): boolean {
  const row = dayRows.value[index]
  if (!row) return false
  for (let i = 0; i < datasetIndex; i++) {
    if (row[SERIES[i]!.key] > 0) return false
  }
  return true
}

const chartData = computed<ChartData<'bar'>>(() => ({
  labels: dayRows.value.map((row) => row.label),
  datasets: SERIES.map((series, datasetIndex) => ({
    label: series.label,
    data: dayRows.value.map((row) => row[series.key]),
    backgroundColor: series.color,
    hoverBackgroundColor: series.color,
    maxBarThickness: 24,
    borderSkipped: false,
    borderColor: COLORS.surface,
    borderWidth: (context: ScriptableContext<'bar'>) =>
      isBottomSegment(datasetIndex, context.dataIndex)
        ? 0
        : { top: 0, right: 0, left: 0, bottom: 2 },
    borderRadius: (context: ScriptableContext<'bar'>) =>
      isTopSegment(datasetIndex, context.dataIndex)
        ? { topLeft: 4, topRight: 4, bottomLeft: 0, bottomRight: 0 }
        : 0,
  })),
}))

const chartOptions = computed<ChartOptions<'bar'>>(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: 250 },
  interaction: { mode: 'index', intersect: false },
  plugins: {
    legend: { display: false },
    tooltip: {
      backgroundColor: '#2c2c2c',
      borderColor: 'rgba(255,255,255,0.10)',
      borderWidth: 1,
      titleColor: '#efefef',
      bodyColor: '#efefef',
      footerColor: COLORS.textSecondary,
      padding: 10,
      boxWidth: 12,
      boxHeight: 2,
      usePointStyle: false,
      callbacks: {
        title: (items) => {
          const row = dayRows.value[items[0]?.dataIndex ?? 0]
          return row
            ? localDate(row.date).toLocaleDateString(undefined, {
                weekday: 'short',
                month: 'short',
                day: 'numeric',
                year: 'numeric',
              })
            : ''
        },
        label: (item) =>
          `${formatNumber(Number(item.raw))}  ${item.dataset.label}`,
        footer: (items) => {
          const row = dayRows.value[items[0]?.dataIndex ?? 0]
          if (!row) return ''
          const lines = [`${formatNumber(row.total)} messages in total`]
          if (row.queued)
            lines.push(`${formatNumber(row.queued)} still in the queue`)
          return lines
        },
      },
    },
  },
  scales: {
    x: {
      stacked: true,
      grid: { display: false },
      border: { color: COLORS.axis },
      ticks: {
        color: COLORS.textSecondary,
        maxRotation: 0,
        autoSkipPadding: 16,
      },
    },
    y: {
      stacked: true,
      beginAtZero: true,
      border: { display: false },
      grid: { color: COLORS.grid },
      ticks: {
        color: COLORS.textSecondary,
        precision: 0,
        maxTicksLimit: 5,
      },
    },
  },
}))

const projectRows = computed(() =>
  (report.value?.projects ?? []).map((project) => ({
    ...project,
    label:
      project.name ||
      (project.project_id
        ? 'Deleted project'
        : 'No project (dashboard and account key)'),
    failedTotal: project.failed + project.expired,
  })),
)

const phoneRows = computed(() => report.value?.phones ?? [])

function limitPercent(sentToday: number, limit: number): number {
  if (!limit) return 0
  return Math.min(100, (sentToday / limit) * 100)
}

function limitColor(sentToday: number, limit: number): string {
  const value = limitPercent(sentToday, limit)
  if (value >= 100) return 'error'
  if (value >= 80) return 'warning'
  return 'primary'
}

async function loadReport() {
  loading.value = true
  try {
    const api = useApi()
    const query: Record<string, string | number> = { days: days.value }
    if (projectId.value) query.project_id = projectId.value
    if (owner.value) query.owner = owner.value
    const response = await api<{ data: ServicesReport }>('/v1/reports', {
      query,
    })
    report.value = response.data
  } catch (error: unknown) {
    notificationsStore.addNotification({
      message: getApiErrorMessage(error, 'Failed to load the report'),
      type: 'error',
    })
  } finally {
    loading.value = false
  }
}

async function loadProjects() {
  try {
    const api = useApi()
    const response = await api<{ data: ServicesProjectWithUsage[] }>(
      '/v1/projects',
    )
    projects.value = response.data ?? []
  } catch {
    projects.value = []
  }
}

watch([days, projectId, owner], () => {
  loadReport()
})

onMounted(async () => {
  await authStore.loadUser()
  await Promise.all([phonesStore.loadPhones(), loadProjects(), loadReport()])
})
</script>

<template>
  <VContainer fluid class="px-0 pt-0">
    <div class="w-100 h-100">
      <VAppBar>
        <VBtn icon to="/threads" aria-label="Back to messages">
          <VIcon :icon="mdiArrowLeft" />
        </VBtn>
        <VToolbarTitle>Reports</VToolbarTitle>
        <VProgressLinear
          color="primary"
          :active="loading"
          :indeterminate="loading"
          absolute
          location="bottom"
        />
      </VAppBar>
      <VContainer class="pt-0">
        <VRow>
          <VCol cols="12" lg="10" offset-lg="1" xl="8" offset-xl="2">
            <div class="reports__filters mt-4 mb-6">
              <VBtnToggle
                v-model="days"
                mandatory
                density="comfortable"
                variant="outlined"
                divided
                aria-label="Date range"
              >
                <VBtn
                  v-for="option in rangeOptions"
                  :key="option.value"
                  :value="option.value"
                >
                  {{ option.title }}
                </VBtn>
              </VBtnToggle>
              <VSelect
                v-model="projectId"
                :items="projectOptions"
                label="Project"
                placeholder="All projects"
                persistent-placeholder
                clearable
                hide-details
                density="compact"
                variant="outlined"
                class="reports__select"
              />
              <VSelect
                v-model="owner"
                :items="phoneOptions"
                label="Phone"
                placeholder="All phones"
                persistent-placeholder
                clearable
                hide-details
                density="compact"
                variant="outlined"
                class="reports__select"
              />
            </div>

            <div
              class="reports__body"
              :class="{ 'reports__body--loading': loading && report }"
            >
              <VCard variant="outlined" class="pa-6 mb-4">
                <div class="reports__hero">
                  <div>
                    <div class="text-body-medium text-medium-emphasis">
                      Messages sent {{ rangeLabel }}
                    </div>
                    <div class="reports__hero-value">
                      {{ formatNumber(summary.total) }}
                    </div>
                    <div
                      v-if="report"
                      class="text-body-small text-medium-emphasis"
                    >
                      Times are in {{ report.timezone }}
                    </div>
                  </div>
                  <div class="reports__rate">
                    <div class="text-body-medium text-medium-emphasis">
                      Sent successfully
                    </div>
                    <div class="text-headline-medium">
                      {{ deliveryRate(summary).toFixed(1) }}%
                    </div>
                    <VProgressLinear
                      :model-value="deliveryRate(summary)"
                      color="primary"
                      bg-color="primary"
                      bg-opacity="0.18"
                      rounded
                      height="6"
                      class="mt-2"
                      aria-label="Share of finished messages which were sent"
                    />
                    <div class="text-body-small text-medium-emphasis mt-1">
                      Of the messages which are not in the queue
                    </div>
                  </div>
                </div>
              </VCard>

              <div class="reports__tiles mb-4">
                <VCard
                  v-for="tile in tiles"
                  :key="tile.label"
                  variant="outlined"
                  class="pa-4"
                >
                  <div
                    class="d-flex align-center ga-2 text-body-medium text-medium-emphasis"
                  >
                    <VIcon size="16" :icon="tile.icon" />
                    {{ tile.label }}
                  </div>
                  <div class="d-flex align-center ga-2 mt-1">
                    <span
                      v-if="tile.color"
                      class="reports__swatch"
                      :style="{ background: tile.color }"
                      aria-hidden="true"
                    />
                    <span class="text-headline-small font-weight-medium">{{
                      formatNumber(tile.value)
                    }}</span>
                  </div>
                  <div class="text-body-small text-medium-emphasis mt-1">
                    {{ tile.note }}
                  </div>
                </VCard>
              </div>

              <VCard variant="outlined" class="pa-6 mb-4">
                <div class="d-flex align-start flex-wrap ga-3 mb-4">
                  <div>
                    <h6 class="text-title-large my-0">Messages per day</h6>
                    <div class="text-body-small text-medium-emphasis">
                      Outgoing messages by the day they were created. Messages
                      in the queue are in the tooltip.
                    </div>
                  </div>
                  <VSpacer />
                  <VBtn
                    variant="text"
                    size="small"
                    :prepend-icon="showTable ? mdiChartBar : mdiTableLarge"
                    @click="showTable = !showTable"
                  >
                    {{ showTable ? 'Show chart' : 'Show table' }}
                  </VBtn>
                </div>
                <ul class="reports__legend mb-3" aria-label="Legend">
                  <li v-for="series in SERIES" :key="series.key">
                    <span
                      class="reports__swatch"
                      :style="{ background: series.color }"
                      aria-hidden="true"
                    />
                    <VIcon
                      v-if="series.key === 'failed'"
                      size="14"
                      :icon="mdiAlertCircleOutline"
                    />
                    {{ series.label }}
                  </li>
                </ul>
                <div v-if="!showTable" class="reports__chart">
                  <ClientOnly>
                    <Bar
                      :data="chartData"
                      :options="chartOptions"
                      aria-label="Messages per day by result"
                      role="img"
                    />
                  </ClientOnly>
                </div>
                <VTable v-else density="compact" class="reports__numbers">
                  <thead>
                    <tr>
                      <th>Day</th>
                      <th class="text-right">Delivered</th>
                      <th class="text-right">Sent</th>
                      <th class="text-right">Failed or expired</th>
                      <th class="text-right">In the queue</th>
                      <th class="text-right">Total</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="row in [...dayRows].reverse()" :key="row.date">
                      <td>{{ row.label }}</td>
                      <td class="text-right">
                        {{ formatNumber(row.delivered) }}
                      </td>
                      <td class="text-right">{{ formatNumber(row.sent) }}</td>
                      <td class="text-right">{{ formatNumber(row.failed) }}</td>
                      <td class="text-right">{{ formatNumber(row.queued) }}</td>
                      <td class="text-right font-weight-medium">
                        {{ formatNumber(row.total) }}
                      </td>
                    </tr>
                  </tbody>
                </VTable>
              </VCard>

              <VRow>
                <VCol cols="12" xl="6">
                  <VCard variant="outlined" class="pa-6 h-100">
                    <h6 class="text-title-large my-0">Projects</h6>
                    <div class="text-body-small text-medium-emphasis mb-3">
                      Messages {{ rangeLabel }} by the API key which sent them
                    </div>
                    <div
                      v-if="projectRows.length === 0"
                      class="text-body-medium text-medium-emphasis py-6"
                    >
                      No messages were sent {{ rangeLabel }}.
                      <NuxtLink to="/projects">Create a project</NuxtLink> to
                      send from your apps.
                    </div>
                    <VTable
                      v-else
                      density="comfortable"
                      class="reports__numbers"
                    >
                      <thead>
                        <tr>
                          <th>Project</th>
                          <th class="text-right">Total</th>
                          <th class="text-right">Delivered</th>
                          <th class="text-right">Failed</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr
                          v-for="row in projectRows"
                          :key="row.project_id ?? 'none'"
                        >
                          <td>
                            <span
                              :class="{
                                'text-medium-emphasis': !row.project_id,
                              }"
                              >{{ row.label }}</span
                            >
                          </td>
                          <td class="text-right">
                            {{ formatNumber(row.total) }}
                          </td>
                          <td class="text-right">
                            {{ formatNumber(row.delivered) }}
                            <span
                              class="text-medium-emphasis text-body-small"
                              >{{ percent(row.delivered, row.total) }}</span
                            >
                          </td>
                          <td class="text-right">
                            {{ formatNumber(row.failedTotal) }}
                          </td>
                        </tr>
                      </tbody>
                    </VTable>
                  </VCard>
                </VCol>
                <VCol cols="12" xl="6">
                  <VCard variant="outlined" class="pa-6 h-100">
                    <h6 class="text-title-large my-0">Phones</h6>
                    <div class="text-body-small text-medium-emphasis mb-3">
                      Messages {{ rangeLabel }} and today's use of the SIM plan
                    </div>
                    <div
                      v-if="phoneRows.length === 0"
                      class="text-body-medium text-medium-emphasis py-6"
                    >
                      No phone sent messages {{ rangeLabel }}.
                    </div>
                    <VTable
                      v-else
                      density="comfortable"
                      class="reports__numbers"
                    >
                      <thead>
                        <tr>
                          <th>Phone</th>
                          <th>Today</th>
                          <th class="text-right">Total</th>
                          <th class="text-right">Failed</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="row in phoneRows" :key="row.phone_number">
                          <td class="text-no-wrap">
                            <VIcon
                              size="10"
                              :icon="mdiCircle"
                              :color="row.online ? 'success' : undefined"
                              class="mr-1"
                              :class="{ 'text-disabled': !row.online }"
                            />
                            {{ formatPhoneNumber(row.phone_number) }}
                            <span class="text-body-small text-medium-emphasis">
                              {{ row.online ? 'online' : 'offline' }}</span
                            >
                          </td>
                          <td class="reports__limit">
                            <div class="text-body-small">
                              {{ formatNumber(row.sent_today) }}
                              <span
                                v-if="row.daily_limit"
                                class="text-medium-emphasis"
                                >/ {{ formatNumber(row.daily_limit) }}</span
                              >
                              <span v-else class="text-medium-emphasis"
                                >· no limit</span
                              >
                            </div>
                            <VProgressLinear
                              v-if="row.daily_limit"
                              :model-value="
                                limitPercent(row.sent_today, row.daily_limit)
                              "
                              :color="
                                limitColor(row.sent_today, row.daily_limit)
                              "
                              bg-opacity="0.18"
                              rounded
                              height="4"
                              class="mt-1"
                              :aria-label="`${row.sent_today} of ${row.daily_limit} messages sent today`"
                            />
                          </td>
                          <td class="text-right">
                            {{ formatNumber(row.total) }}
                          </td>
                          <td class="text-right">
                            {{ formatNumber(row.failed + row.expired) }}
                          </td>
                        </tr>
                      </tbody>
                    </VTable>
                    <div class="text-body-small text-medium-emphasis mt-3">
                      Set the daily SMS limit of each SIM on the
                      <NuxtLink to="/settings#phones">settings page</NuxtLink>.
                    </div>
                  </VCard>
                </VCol>
              </VRow>
            </div>
          </VCol>
        </VRow>
      </VContainer>
    </div>
  </VContainer>
</template>

<style scoped lang="scss">
.reports__filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.reports__select {
  max-width: 240px;
  min-width: 180px;
}

.reports__body {
  transition: opacity 0.2s ease;
}

.reports__body--loading {
  opacity: 0.55;
}

.reports__hero {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
}

.reports__hero-value {
  font-size: 56px;
  line-height: 1.1;
  font-weight: 600;
  letter-spacing: -0.02em;
}

.reports__rate {
  min-width: 240px;
}

.reports__tiles {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 16px;
}

.reports__swatch {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 2px;
  flex-shrink: 0;
}

.reports__legend {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 20px;
  padding: 0;
  list-style: none;
  font-size: 13px;
  color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));

  li {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
}

.reports__chart {
  height: 280px;
}

.reports__numbers {
  font-variant-numeric: tabular-nums;

  tbody tr:hover {
    background-color: transparent !important;
  }
}

.reports__limit {
  min-width: 120px;
}
</style>
