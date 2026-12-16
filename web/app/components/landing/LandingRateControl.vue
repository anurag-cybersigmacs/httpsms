<script setup lang="ts">
import {
  mdiArrowRight,
  mdiCellphone,
  mdiMessageTextOutline,
  mdiRefresh,
  mdiTimerSandComplete,
  mdiSimOutline,
} from '@mdi/js'

// messages_per_minute accepts 0-30 on the API; these are common choices.
const rates = [1, 3, 6, 10, 30]
const rate = ref(3)
const interval = computed(() => 60 / rate.value)
const intervalLabel = computed(() =>
  interval.value === 1 ? '1 second' : `${interval.value} seconds`,
)

// The animation runs ten times faster than real time.
const SPEEDUP = 10
const queue = ref<number[]>([])
const sent = ref(0)
const root = ref<HTMLElement | null>(null)
let nextId = 0
let timer: ReturnType<typeof setTimeout> | undefined
let observer: IntersectionObserver | null = null
let visible = false
let reducedMotion = false

for (let index = 0; index < 7; index++) queue.value.push(nextId++)

function tick() {
  queue.value = [...queue.value.slice(1), nextId++]
  sent.value++
  schedule()
}

function schedule() {
  clearTimeout(timer)
  if (!visible || reducedMotion) return
  timer = setTimeout(tick, Math.max(350, (interval.value * 1000) / SPEEDUP))
}

watch(rate, () => {
  sent.value = 0
  schedule()
})

onMounted(() => {
  reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (!root.value || !('IntersectionObserver' in window)) return
  observer = new IntersectionObserver(([entry]) => {
    visible = Boolean(entry?.isIntersecting)
    schedule()
  })
  observer.observe(root.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  clearTimeout(timer)
})
</script>

<template>
  <section
    id="rate-control"
    ref="root"
    class="hs-section hs-rate"
    aria-labelledby="rate-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="E · Intelligent sending control"
        heading-id="rate-title"
        lead="Configure message sending rates and automatically queue messages to control the delivery frequency, so your carrier never sees a sudden burst from your SIM."
      >
        Control Your Messaging.
        <span class="hs-gradient-text">Protect Your Sending Limits.</span>
      </LandingSectionHeading>

      <div v-reveal="100" class="hs-rate-stage hs-glass">
        <fieldset class="hs-rate-picker">
          <legend>Send rate</legend>
          <label
            v-for="option in rates"
            :key="option"
            class="hs-rate-option"
            :class="{ 'is-active': option === rate }"
          >
            <input v-model="rate" type="radio" name="hs-rate" :value="option" />
            {{ option }}<small>/min</small>
          </label>
        </fieldset>

        <p class="hs-rate-readout" aria-live="polite">
          <span class="hs-rate-number">{{ rate }}</span>
          <span>
            messages per minute =
            <strong class="hs-gradient-text"
              >one message every {{ intervalLabel }}</strong
            >
          </span>
        </p>

        <div class="hs-rate-lane" aria-hidden="true">
          <div class="hs-rate-queue">
            <span class="hs-rate-lane-label hs-mono">Queue</span>
            <TransitionGroup name="hs-queue" tag="div" class="hs-rate-tokens">
              <span v-for="id in queue" :key="id" class="hs-rate-token">
                <LandingIcon :path="mdiMessageTextOutline" />
              </span>
            </TransitionGroup>
          </div>
          <div class="hs-rate-gate">
            <span class="hs-rate-pulse" />
            <span class="hs-mono">every {{ interval }}s</span>
          </div>
          <div class="hs-rate-phone">
            <LandingIcon :path="mdiCellphone" />
            <span class="hs-mono">sent {{ sent }}</span>
          </div>
        </div>
        <p class="hs-rate-note">Animation shown 10× faster than real time.</p>
      </div>

      <ul class="hs-rate-extras">
        <li v-reveal>
          <LandingIcon :path="mdiRefresh" />
          <strong>Automatic retries</strong>
          <span
            >Make up to 5 send attempts when the phone does not confirm a
            message in time.</span
          >
        </li>
        <li v-reveal="70">
          <LandingIcon :path="mdiTimerSandComplete" />
          <strong>Message expiry</strong>
          <span
            >Give each attempt between 1 minute and 1 hour to complete.</span
          >
        </li>
        <li v-reveal="140">
          <LandingIcon :path="mdiSimOutline" />
          <strong>SIM selection</strong>
          <span>Choose SIM 1 or SIM 2 on dual-SIM phones.</span>
        </li>
      </ul>

      <p v-reveal class="hs-rate-cta">
        <a
          href="https://docs.httpsms.com/features/control-sms-send-rate"
          class="hs-link"
          target="_blank"
          rel="noopener"
        >
          Send rate documentation <LandingIcon :path="mdiArrowRight" />
        </a>
      </p>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-rate-stage {
  max-width: 980px;
  margin: clamp(40px, 5vw, 64px) auto 0;
  padding: clamp(22px, 3vw, 40px);
  border-radius: var(--hs-radius-xl);
}

.hs-rate-picker {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: center;
  margin: 0;
  padding: 0;
  border: 0;

  legend {
    width: 100%;
    margin-bottom: 14px;
    color: var(--hs-dim);
    font-family: var(--hs-font-mono);
    font-size: 11.5px;
    letter-spacing: 0.12em;
    text-align: center;
    text-transform: uppercase;
  }
}

.hs-rate-option {
  position: relative;
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  padding: 10px 18px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 12px;
  background: rgb(255 255 255 / 3%);
  font-family: var(--hs-font-display);
  font-size: 18px;
  font-weight: 600;
  cursor: pointer;
  transition:
    border-color 0.25s ease,
    background-color 0.25s ease,
    transform 0.3s var(--hs-ease);

  small {
    color: var(--hs-muted);
    font-family: var(--hs-font-body);
    font-size: 12px;
    font-weight: 500;
  }

  input {
    position: absolute;
    opacity: 0;
    pointer-events: none;
  }

  &:hover {
    transform: translateY(-2px);
  }

  &:focus-within {
    outline: 2px solid var(--hs-cyan);
    outline-offset: 3px;
  }

  &.is-active {
    border-color: rgb(0 212 255 / 60%);
    background: rgb(0 212 255 / 12%);
    box-shadow: 0 0 30px -8px rgb(0 212 255 / 60%);
  }
}

.hs-rate-readout {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
  align-items: center;
  justify-content: center;
  margin: 30px 0 0;
  color: var(--hs-muted);
  font-size: clamp(1rem, 0.9rem + 0.5vw, 1.25rem);
  text-align: center;

  strong {
    font-weight: 600;
  }
}

.hs-rate-number {
  font-family: var(--hs-font-display);
  font-size: clamp(2.6rem, 2rem + 2vw, 3.6rem);
  font-weight: 600;
  line-height: 1;
  color: var(--hs-text);
}

.hs-rate-lane {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: 18px;
  align-items: center;
  margin-top: 34px;
  padding: 18px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius);
  background: rgb(7 11 20 / 55%);
}

.hs-rate-queue {
  position: relative;
  overflow: hidden;
}

.hs-rate-lane-label {
  display: block;
  margin-bottom: 10px;
  color: var(--hs-dim);
  font-size: 10.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-rate-tokens {
  position: relative;
  display: flex;
  flex-direction: row-reverse;
  gap: 10px;
  justify-content: flex-start;
  min-height: 44px;
}

.hs-rate-token {
  display: grid;
  flex: none;
  place-items: center;
  width: 44px;
  height: 44px;
  border: 1px solid rgb(54 124 255 / 40%);
  border-radius: 12px;
  background: linear-gradient(
    145deg,
    rgb(54 124 255 / 22%),
    rgb(0 212 255 / 8%)
  );
  color: #9cc2ff;

  svg {
    width: 20px;
    height: 20px;
  }
}

.hs-queue-move,
.hs-queue-enter-active,
.hs-queue-leave-active {
  transition:
    transform 0.45s var(--hs-ease),
    opacity 0.45s ease;
}

.hs-queue-leave-active {
  position: absolute;
  right: 0;
}

.hs-queue-enter-from {
  opacity: 0;
  transform: translateX(-30px);
}

.hs-queue-leave-to {
  opacity: 0;
  transform: translateX(60px) scale(0.7);
}

.hs-rate-gate {
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: center;
  color: var(--hs-cyan);
  font-size: 11px;
}

.hs-rate-pulse {
  width: 70px;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--hs-cyan), transparent);
  box-shadow: 0 0 12px var(--hs-cyan);
}

.hs-rate-phone {
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-items: center;
  padding: 12px 16px;
  border: 1px solid rgb(0 212 255 / 35%);
  border-radius: 14px;
  background: rgb(0 212 255 / 6%);
  color: var(--hs-muted);
  font-size: 11px;

  svg {
    width: 30px;
    height: 30px;
    color: var(--hs-cyan);
  }
}

.hs-rate-note {
  margin: 12px 0 0;
  color: var(--hs-dim);
  font-size: 12px;
  text-align: center;
}

.hs-rate-extras {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
  max-width: 980px;
  margin: 28px auto 0;
  padding: 0;
  list-style: none;

  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 4px 12px;
    color: var(--hs-muted);
    font-size: 14px;
    line-height: 1.55;
  }

  svg {
    grid-row: span 2;
    width: 22px;
    height: 22px;
    color: var(--hs-violet);
  }

  strong {
    color: var(--hs-text);
    font-weight: 600;
  }
}

.hs-rate-cta {
  margin: 32px 0 0;
  text-align: center;
}

@media (width <= 840px) {
  .hs-rate-extras {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width <= 600px) {
  .hs-rate-lane {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .hs-rate-gate {
    display: none;
  }

  .hs-rate-token {
    width: 38px;
    height: 38px;
  }
}
</style>
