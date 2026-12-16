<script setup lang="ts">
import {
  mdiHeartPulse,
  mdiEmailAlertOutline,
  mdiWebhook,
  mdiTrayFull,
  mdiAlertCircleOutline,
  mdiChartTimelineVariant,
} from '@mdi/js'

const signals = [
  {
    icon: mdiHeartPulse,
    title: 'Device status',
    text: 'The Android app checks in every 15 minutes. The Heartbeats page shows the history for each phone.',
  },
  {
    icon: mdiEmailAlertOutline,
    title: 'Offline notifications',
    text: 'If a phone goes quiet for about an hour, you get an email so you can check on it before customers notice.',
  },
  {
    icon: mdiWebhook,
    title: 'Status events',
    text: 'phone.heartbeat.offline and phone.heartbeat.online events reach your webhooks too.',
  },
  {
    icon: mdiChartTimelineVariant,
    title: 'Messaging activity',
    text: 'Follow every message from pending to sent and delivered in the dashboard.',
  },
  {
    icon: mdiTrayFull,
    title: 'Queue monitoring',
    text: 'Pending messages stay visible until your phone picks them up.',
  },
  {
    icon: mdiAlertCircleOutline,
    title: 'Error visibility',
    text: 'Failed and expired messages show their reason and can trigger email alerts.',
  },
]
</script>

<template>
  <section
    id="monitoring"
    class="hs-section hs-monitoring"
    aria-labelledby="monitoring-title"
  >
    <div class="hs-container">
      <div class="hs-monitoring-panel hs-glass">
        <div class="hs-monitoring-copy">
          <LandingSectionHeading
            eyebrow="G · Real-time monitoring"
            heading-id="monitoring-title"
            lead="Monitor Android device connectivity and messaging availability. When something needs your attention, you hear about it first."
          >
            Know What's Happening.
            <span class="hs-gradient-text">The Moment It Happens.</span>
          </LandingSectionHeading>
        </div>

        <div class="hs-monitoring-scope" aria-hidden="true">
          <div class="hs-monitoring-scope-head">
            <span><i class="hs-dot" /> Phone ···0199 · online</span>
            <span class="hs-mono">heartbeat · every 15 min</span>
          </div>
          <svg viewBox="0 0 600 140" preserveAspectRatio="none">
            <defs>
              <linearGradient id="hs-ecg" x1="0" x2="1">
                <stop offset="0" stop-color="#00d4ff" stop-opacity="0" />
                <stop offset="0.35" stop-color="#00d4ff" />
                <stop offset="1" stop-color="#895bff" />
              </linearGradient>
            </defs>
            <g class="hs-monitoring-gridlines">
              <line
                v-for="x in 11"
                :key="x"
                :x1="x * 55"
                y1="0"
                :x2="x * 55"
                y2="140"
              />
              <line
                v-for="y in 3"
                :key="`y${y}`"
                x1="0"
                :y1="y * 35"
                x2="600"
                :y2="y * 35"
              />
            </g>
            <path
              class="hs-monitoring-line"
              d="M0 80 H70 L82 80 L92 30 L104 120 L116 70 L124 80 H220 L232 80 L242 30 L254 120 L266 70 L274 80 H370 L382 80 L392 30 L404 120 L416 70 L424 80 H520 L532 80 L542 30 L554 120 L566 70 L574 80 H600"
              stroke="url(#hs-ecg)"
            />
          </svg>
          <div class="hs-monitoring-timeline">
            <span><b class="is-ok" />Heartbeat received</span>
            <span><b class="is-ok" />Heartbeat received</span>
            <span><b class="is-warn" />No heartbeat for ~1 h → email</span>
          </div>
        </div>
      </div>

      <ul class="hs-monitoring-signals">
        <li
          v-for="(signal, index) in signals"
          :key="signal.title"
          v-reveal="index * 60"
        >
          <LandingIcon :path="signal.icon" />
          <strong>{{ signal.title }}</strong>
          <span>{{ signal.text }}</span>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-monitoring-panel {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  gap: clamp(28px, 4vw, 64px);
  align-items: center;
  padding: clamp(24px, 4vw, 56px);
  overflow: hidden;
  border-radius: var(--hs-radius-xl);
  background:
    radial-gradient(
      ellipse 50% 80% at 100% 50%,
      rgb(0 212 255 / 10%),
      transparent 70%
    ),
    linear-gradient(180deg, rgb(16 28 48 / 85%), rgb(10 17 31 / 85%));
}

.hs-monitoring-scope {
  padding: 18px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius);
  background: rgb(5 9 17 / 75%);

  svg {
    display: block;
    width: 100%;
    height: 150px;
    margin-top: 12px;
  }
}

.hs-monitoring-scope-head {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;

  span:first-child {
    display: inline-flex;
    gap: 8px;
    align-items: center;
  }

  .hs-mono {
    color: var(--hs-dim);
    font-size: 11.5px;
    font-weight: 400;
  }
}

.hs-monitoring-gridlines line {
  stroke: rgb(154 170 192 / 8%);
  stroke-width: 1;
}

.hs-monitoring-line {
  fill: none;
  stroke-width: 2.5;
  stroke-linejoin: round;
  stroke-dasharray: 1400;
  stroke-dashoffset: 1400;
  filter: drop-shadow(0 0 6px rgb(0 212 255 / 70%));
  animation: hs-ecg 5s linear infinite;
}

.hs-monitoring-timeline {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin-top: 12px;
  color: var(--hs-muted);
  font-size: 12px;

  span {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  b {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }

  .is-ok {
    background: var(--hs-green);
  }

  .is-warn {
    background: var(--hs-amber);
  }
}

.hs-monitoring-signals {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 36px 40px;
  margin: 48px 0 0;
  padding: 0;
  list-style: none;

  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 4px 14px;
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }

  svg {
    grid-row: span 2;
    width: 24px;
    height: 24px;
    margin-top: 1px;
    color: var(--hs-cyan);
  }

  strong {
    color: var(--hs-text);
    font-weight: 600;
  }
}

@keyframes hs-ecg {
  to {
    stroke-dashoffset: 0;
  }
}

@media (width <= 1145px) {
  .hs-monitoring-panel {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-monitoring-signals {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 600px) {
  .hs-monitoring-timeline {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-monitoring-signals {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-monitoring-line {
    stroke-dashoffset: 0;
    animation: none;
  }
}
</style>
