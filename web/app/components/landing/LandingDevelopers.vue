<script setup lang="ts">
import {
  mdiContentCopy,
  mdiCheck,
  mdiLanguageJavascript,
  mdiLanguagePython,
  mdiLanguageGo,
  mdiConsoleLine,
  mdiArrowRight,
  mdiApi,
  mdiReplay,
  mdiWebhook,
} from '@mdi/js'

const config = useRuntimeConfig()
const appStore = useAppStore()

const apiBase = computed(() => config.public.apiBaseUrl.replace(/\/$/, ''))
const apiHost = computed(() => apiBase.value.replace(/^https?:\/\//, ''))
const settingsUrl = computed(() => `${appStore.appData.url}/settings`)

type TabId = 'javascript' | 'python' | 'go' | 'curl'

const tabs = computed(() => [
  {
    id: 'javascript' as TabId,
    label: 'JavaScript',
    icon: mdiLanguageJavascript,
    file: 'send-sms.mjs',
    language: 'javascript',
    install: '',
    code: `// Get your API key from ${settingsUrl.value}
const response = await fetch('${apiBase.value}/v1/messages/send', {
  method: 'POST',
  headers: {
    'x-api-key': 'YOUR_API_KEY',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    content: 'This is a sample text message',
    from: '+18005550199', // your Android phone number
    to: '+18005550100',
  }),
})

const { data } = await response.json()
console.log(data.id) // ID of the queued message`,
  },
  {
    id: 'python' as TabId,
    label: 'Python',
    icon: mdiLanguagePython,
    file: 'send_sms.py',
    language: 'python',
    install: 'pip install requests',
    code: `import requests

# Get your API key from ${settingsUrl.value}
response = requests.post(
    "${apiBase.value}/v1/messages/send",
    headers={"x-api-key": "YOUR_API_KEY"},
    json={
        "content": "This is a sample text message",
        "from": "+18005550199",  # your Android phone number
        "to": "+18005550100",
    },
)
response.raise_for_status()

print(response.json()["data"]["id"])  # ID of the queued message`,
  },
  {
    id: 'go' as TabId,
    label: 'Go',
    icon: mdiLanguageGo,
    file: 'main.go',
    language: 'go',
    install: '',
    code: `package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	body, _ := json.Marshal(map[string]string{
		"content": "This is a sample text message",
		"from":    "+18005550199", // your Android phone number
		"to":      "+18005550100",
	})

	request, err := http.NewRequest(http.MethodPost, "${apiBase.value}/v1/messages/send", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	// Get your API key from ${settingsUrl.value}
	request.Header.Set("x-api-key", "YOUR_API_KEY")
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()

	var result struct {
		Data struct {
			ID string \`json:"id"\`
		} \`json:"data"\`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}

	log.Println(result.Data.ID) // ID of the queued message
}`,
  },
  {
    id: 'curl' as TabId,
    label: 'cURL',
    icon: mdiConsoleLine,
    file: 'terminal',
    language: 'bash',
    install: '',
    code: `# Get your API key from ${settingsUrl.value}
curl --request POST '${apiBase.value}/v1/messages/send' \\
  --header 'x-api-key: YOUR_API_KEY' \\
  --header 'Content-Type: application/json' \\
  --data '{
    "from": "+18005550199",
    "to": "+18005550100",
    "content": "This is a sample text message"
  }'`,
  },
])

const selected = ref<TabId>('javascript')
const current = computed(
  () => tabs.value.find((tab) => tab.id === selected.value) ?? tabs.value[0]!,
)
const tabRefs = ref<HTMLButtonElement[]>([])

function onTabKeydown(event: KeyboardEvent, index: number) {
  if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return
  event.preventDefault()
  const step = event.key === 'ArrowRight' ? 1 : -1
  const next = (index + step + tabs.value.length) % tabs.value.length
  selected.value = tabs.value[next]!.id
  tabRefs.value[next]?.focus()
}

const copied = ref(false)
const copyFailed = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined

async function copyCode() {
  try {
    await navigator.clipboard.writeText(current.value.code)
    copied.value = true
    copyFailed.value = false
  } catch {
    copyFailed.value = true
  }
  clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
    copyFailed.value = false
  }, 2000)
}

// Response preview: reveals line by line when it scrolls into view.
const responseLines = [
  '{',
  '  "status": "success",',
  '  "message": "message added to queue",',
  '  "data": {',
  '    "id": "32343a19-da5e-4b1b-a767-3298a73703cb",',
  '    "owner": "+18005550199",',
  '    "contact": "+18005550100",',
  '    "content": "This is a sample text message",',
  '    "type": "mobile-terminated",',
  '    "status": "pending",',
  '    "sim": "SIM1",',
  '    "encrypted": false',
  '  }',
  '}',
]
const shownLines = ref(responseLines.length)
const preview = ref<HTMLElement | null>(null)
let lineTimer: ReturnType<typeof setInterval> | undefined
let observer: IntersectionObserver | null = null
let reducedMotion = false

function playPreview() {
  clearInterval(lineTimer)
  if (reducedMotion) {
    shownLines.value = responseLines.length
    return
  }
  shownLines.value = 0
  lineTimer = setInterval(() => {
    shownLines.value++
    if (shownLines.value >= responseLines.length) clearInterval(lineTimer)
  }, 90)
}

onMounted(() => {
  reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reducedMotion || !preview.value || !('IntersectionObserver' in window)) {
    return
  }
  shownLines.value = 0
  observer = new IntersectionObserver(
    ([entry]) => {
      if (entry?.isIntersecting) {
        observer?.disconnect()
        playPreview()
      }
    },
    { threshold: 0.4 },
  )
  observer.observe(preview.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  clearInterval(lineTimer)
  clearTimeout(copyTimer)
})
</script>

<template>
  <section
    id="code-examples"
    class="hs-section hs-dev"
    aria-labelledby="dev-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="Developer experience"
        heading-id="dev-title"
        lead="A plain REST API you can call from any language, with no SDK to install. These examples already point at this server."
      >
        Everything Developers Need to
        <span class="hs-gradient-text">Build Smarter Messaging.</span>
      </LandingSectionHeading>

      <div class="hs-dev-layout">
        <div v-reveal class="hs-dev-editor">
          <div class="hs-dev-editor-bar">
            <div class="hs-dev-tabs" role="tablist" aria-label="Code examples">
              <button
                v-for="(tab, index) in tabs"
                :id="`dev-tab-${tab.id}`"
                :key="tab.id"
                ref="tabRefs"
                type="button"
                role="tab"
                class="hs-dev-tab"
                :class="{ 'is-active': tab.id === selected }"
                :aria-selected="tab.id === selected"
                aria-controls="dev-panel"
                :tabindex="tab.id === selected ? 0 : -1"
                @click="selected = tab.id"
                @keydown="onTabKeydown($event, index)"
              >
                <LandingIcon :path="tab.icon" />
                {{ tab.label }}
              </button>
            </div>
            <button
              type="button"
              class="hs-dev-copy"
              :class="{ 'is-done': copied }"
              @click="copyCode"
            >
              <LandingIcon :path="copied ? mdiCheck : mdiContentCopy" />
              <span aria-live="polite">{{
                copied ? 'Copied' : copyFailed ? 'Copy failed' : 'Copy code'
              }}</span>
            </button>
          </div>

          <div
            id="dev-panel"
            class="hs-dev-panel"
            role="tabpanel"
            :aria-labelledby="`dev-tab-${current.id}`"
            tabindex="0"
          >
            <div class="hs-dev-file hs-mono">
              <span>{{ current.file }}</span>
              <span v-if="current.install" class="hs-dev-install"
                >$ {{ current.install }}</span
              >
            </div>
            <LandingCodeBlock
              :key="current.id"
              class="hs-dev-code"
              :code="current.code"
              :language="current.language"
            />
          </div>
        </div>

        <div class="hs-dev-side">
          <div v-reveal="100" class="hs-dev-request hs-glass">
            <p class="hs-dev-label hs-mono">Request</p>
            <div class="hs-dev-request-line">
              <span class="hs-dev-method">POST</span>
              <code>/v1/messages/send</code>
            </div>
            <dl class="hs-dev-headers hs-mono">
              <div>
                <dt>Host</dt>
                <dd>{{ apiHost }}</dd>
              </div>
              <div>
                <dt>x-api-key</dt>
                <dd>YOUR_API_KEY</dd>
              </div>
              <div>
                <dt>Content-Type</dt>
                <dd>application/json</dd>
              </div>
            </dl>
            <div class="hs-dev-wire" aria-hidden="true"><i /></div>
          </div>

          <div ref="preview" v-reveal="160" class="hs-dev-response hs-glass">
            <div class="hs-dev-response-head">
              <p class="hs-dev-label hs-mono">
                Example response <span>· 200 OK · illustrative</span>
              </p>
              <button
                type="button"
                class="hs-dev-replay"
                aria-label="Replay response preview"
                @click="playPreview"
              >
                <LandingIcon :path="mdiReplay" />
              </button>
            </div>
            <pre
              class="hs-dev-json"
              aria-label="Example JSON response"
            ><code><span v-for="(line, index) in responseLines" :key="index" class="hs-dev-json-line" :class="{ 'is-shown': index < shownLines }">{{ line }}</span></code></pre>
            <p class="hs-dev-note">
              The message is queued as <code>pending</code>. Your phone sends it
              and status updates arrive through webhooks or the API.
            </p>
          </div>
        </div>
      </div>

      <div v-reveal class="hs-dev-links">
        <NuxtLink to="/developers#api" class="hs-btn hs-btn-primary">
          <LandingIcon :path="mdiApi" /> Explore the REST API
        </NuxtLink>
        <NuxtLink to="/developers#webhooks" class="hs-chip">
          <LandingIcon :path="mdiWebhook" /> Webhook events
        </NuxtLink>
        <NuxtLink :to="{ name: 'settings' }" class="hs-link">
          Get your API key <LandingIcon :path="mdiArrowRight" />
        </NuxtLink>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-dev {
  background:
    radial-gradient(
      ellipse 50% 40% at 30% 60%,
      rgb(0 212 255 / 8%),
      transparent 70%
    ),
    linear-gradient(180deg, transparent, var(--hs-bg-2) 35%, transparent);
}

.hs-dev-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
  gap: 24px;
  align-items: start;
  margin-top: clamp(44px, 5vw, 72px);
}

.hs-dev-editor {
  overflow: hidden;
  border: 1px solid var(--hs-line-strong);
  border-radius: var(--hs-radius-lg);
  background: #060a13;
  box-shadow:
    0 60px 120px -50px rgb(0 0 0 / 95%),
    0 0 0 1px rgb(0 212 255 / 5%),
    0 0 90px -40px rgb(0 212 255 / 35%);
}

.hs-dev-editor-bar {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border-bottom: 1px solid var(--hs-line);
  background: #0a111f;
}

.hs-dev-tabs {
  display: flex;
  gap: 4px;
  overflow-x: auto;
  scrollbar-width: none;
}

.hs-dev-tab {
  display: inline-flex;
  flex: none;
  gap: 8px;
  align-items: center;
  padding: 8px 12px;
  border: 1px solid transparent;
  border-radius: 10px;
  background: none;
  color: var(--hs-muted);
  font: inherit;
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  transition:
    background-color 0.2s ease,
    color 0.2s ease;

  svg {
    width: 18px;
    height: 18px;
  }

  &:hover {
    color: var(--hs-text);
  }

  &.is-active {
    border-color: var(--hs-line-strong);
    background: rgb(255 255 255 / 5%);
    color: var(--hs-text);
  }
}

.hs-dev-copy {
  display: inline-flex;
  flex: none;
  gap: 6px;
  align-items: center;
  padding: 8px 12px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 10px;
  background: rgb(255 255 255 / 3%);
  color: var(--hs-text);
  font: inherit;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;

  svg {
    width: 16px;
    height: 16px;
  }

  &:hover {
    border-color: rgb(0 212 255 / 45%);
  }

  &.is-done {
    border-color: rgb(46 230 166 / 50%);
    color: var(--hs-green);
  }
}

.hs-dev-panel:focus-visible {
  outline-offset: -2px;
}

.hs-dev-file {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  justify-content: space-between;
  padding: 10px 20px;
  border-bottom: 1px solid rgb(154 170 192 / 8%);
  color: var(--hs-dim);
  font-size: 12px;
}

.hs-dev-install {
  color: #8fb6ff;
}

.hs-dev-code {
  overflow-x: auto;

  :deep(pre) {
    margin: 0;
    padding: 20px;
    font-family: var(--hs-font-mono);
    font-size: 13px;
    line-height: 1.7;
    tab-size: 4;
  }

  :deep(code) {
    font-family: inherit;
  }
}

.hs-dev-side {
  display: grid;
  gap: 18px;
}

.hs-dev-label {
  margin: 0;
  color: var(--hs-dim);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;

  span {
    letter-spacing: 0;
    text-transform: none;
  }
}

.hs-dev-request {
  position: relative;
  padding: 20px;
  border-radius: var(--hs-radius-lg);
}

.hs-dev-request-line {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-top: 12px;

  code {
    font-family: var(--hs-font-mono);
    font-size: 14px;
  }
}

.hs-dev-method {
  padding: 4px 8px;
  border-radius: 7px;
  background: rgb(46 230 166 / 14%);
  color: var(--hs-green);
  font-family: var(--hs-font-mono);
  font-size: 11px;
  font-weight: 600;
}

.hs-dev-headers {
  display: grid;
  gap: 6px;
  margin: 14px 0 0;
  font-size: 12px;

  div {
    display: flex;
    gap: 10px;
    min-width: 0;
  }

  dt {
    color: #7fc8ff;
  }

  dt::after {
    content: ':';
  }

  dd {
    overflow: hidden;
    margin: 0;
    color: var(--hs-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.hs-dev-wire {
  position: absolute;
  bottom: -19px;
  left: 50%;
  width: 2px;
  height: 20px;
  overflow: hidden;
  background: rgb(0 212 255 / 20%);

  i {
    position: absolute;
    left: 0;
    width: 2px;
    height: 8px;
    background: var(--hs-cyan);
    box-shadow: 0 0 8px var(--hs-cyan);
    animation: hs-dev-wire 1.2s linear infinite;
  }
}

@keyframes hs-dev-wire {
  from {
    top: -8px;
  }

  to {
    top: 20px;
  }
}

.hs-dev-response {
  padding: 20px;
  border-radius: var(--hs-radius-lg);
}

.hs-dev-response-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.hs-dev-replay {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 9px;
  background: none;
  color: var(--hs-muted);
  cursor: pointer;

  svg {
    width: 16px;
    height: 16px;
  }

  &:hover {
    color: var(--hs-text);
  }
}

.hs-dev-json {
  min-height: 300px;
  margin: 12px 0 0;
  overflow-x: auto;
  color: #c9d4e5;
  font-family: var(--hs-font-mono);
  font-size: 12px;
  line-height: 1.65;
}

.hs-dev-json-line {
  display: block;
  min-height: 1.65em;
  white-space: pre;
  opacity: 0;
  transition: opacity 0.25s ease;

  &.is-shown {
    opacity: 1;
  }
}

.hs-dev-note {
  margin: 12px 0 0;
  color: var(--hs-muted);
  font-size: 13px;
  line-height: 1.55;

  code {
    color: var(--hs-amber);
    font-family: var(--hs-font-mono);
  }
}

.hs-dev-links {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 16px;
  align-items: center;
  justify-content: center;
  margin-top: 40px;

  .hs-chip {
    text-decoration: none;
  }
}

@media (width <= 1145px) {
  .hs-dev-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-dev-side {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }

  .hs-dev-wire {
    display: none;
  }
}

@media (width <= 700px) {
  .hs-dev-side {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-dev-copy span {
    display: none;
  }

  .hs-dev-code :deep(pre) {
    padding: 16px;
    font-size: 12px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-dev-wire i {
    animation: none;
  }
}
</style>
