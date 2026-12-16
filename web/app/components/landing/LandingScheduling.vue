<script setup lang="ts">
import {
  mdiArrowRight,
  mdiCalendarClockOutline,
  mdiTableClock,
  mdiClockTimeNineOutline,
  mdiTrayFull,
} from '@mdi/js'

const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
// Hours of the day (0-24) for the illustrative messages on the calendar.
const pins = [
  { day: 0, hour: 9.25, tone: 'cyan' },
  { day: 1, hour: 13.5, tone: 'violet' },
  { day: 2, hour: 9, tone: 'cyan' },
  { day: 2, hour: 10.25, tone: 'cyan' },
  { day: 3, hour: 15.75, tone: 'blue' },
  { day: 4, hour: 11, tone: 'violet' },
  { day: 5, hour: 9, tone: 'blue', waiting: true },
]
const startHour = 6
const endHour = 22
const span = endHour - startHour

function top(hour: number) {
  return `${((hour - startHour) / span) * 100}%`
}

const points = [
  {
    icon: mdiCalendarClockOutline,
    title: 'Scheduled messages',
    text: 'Add send_at to any API request to deliver up to 20 days later.',
  },
  {
    icon: mdiTableClock,
    title: 'Campaign scheduling',
    text: 'Fill the optional SendTime column of a bulk upload, row by row.',
  },
  {
    icon: mdiClockTimeNineOutline,
    title: 'Delivery windows',
    text: 'Attach a send schedule, such as business hours in your timezone, to a phone.',
  },
  {
    icon: mdiTrayFull,
    title: 'Queue and intervals',
    text: 'Messages outside a window wait in the queue and go out at your send rate.',
  },
]
</script>

<template>
  <section
    id="scheduling"
    class="hs-section hs-schedule"
    aria-labelledby="schedule-title"
  >
    <div class="hs-container">
      <div class="hs-schedule-head">
        <LandingSectionHeading
          eyebrow="D · Smart message scheduling"
          heading-id="schedule-title"
        >
          Every Message.
          <span class="hs-gradient-text">At the Right Time.</span>
        </LandingSectionHeading>
        <div v-reveal="80">
          <p class="hs-lead">
            Schedule SMS messages in advance and control when your
            communications reach their recipients, from a single reminder to a
            full campaign.
          </p>
          <a
            href="https://docs.httpsms.com/features/scheduling-sms-messages"
            class="hs-link hs-schedule-link"
            target="_blank"
            rel="noopener"
          >
            Scheduling documentation <LandingIcon :path="mdiArrowRight" />
          </a>
        </div>
      </div>

      <div v-reveal="120" class="hs-schedule-board hs-glass" aria-hidden="true">
        <div class="hs-schedule-board-head">
          <span class="hs-schedule-name">
            <i /> Business Hours
            <small class="hs-mono"
              >Mon–Fri · 09:00–17:00 · Europe/Tallinn</small
            >
          </span>
          <code class="hs-schedule-code"
            >"send_at": "2026-03-14T09:00:00+02:00"</code
          >
        </div>
        <div class="hs-schedule-grid">
          <div class="hs-schedule-hours">
            <span
              v-for="hour in [6, 9, 12, 15, 18, 21]"
              :key="hour"
              :style="{ top: top(hour) }"
            >
              {{ String(hour).padStart(2, '0') }}:00
            </span>
          </div>
          <div
            v-for="(day, index) in days"
            :key="day"
            class="hs-schedule-day"
            :class="{ 'is-weekend': index > 4 }"
          >
            <span class="hs-schedule-day-name">{{ day }}</span>
            <div class="hs-schedule-track">
              <span
                v-if="index < 5"
                class="hs-schedule-window"
                :style="{ top: top(9), height: `${(8 / span) * 100}%` }"
              />
              <span
                v-for="(pin, pinIndex) in pins.filter((p) => p.day === index)"
                :key="pinIndex"
                class="hs-schedule-pin"
                :class="[`is-${pin.tone}`, { 'is-waiting': pin.waiting }]"
                :style="{ top: top(pin.hour) }"
              />
            </div>
          </div>
        </div>
        <div class="hs-schedule-legend">
          <span><i class="is-window" /> Send window</span>
          <span><i class="is-cyan" /> Scheduled message</span>
          <span><i class="is-waiting" /> Waits for the next window</span>
        </div>
      </div>

      <ul class="hs-schedule-points">
        <li
          v-for="(point, index) in points"
          :key="point.title"
          v-reveal="index * 70"
        >
          <LandingIcon :path="point.icon" />
          <strong>{{ point.title }}</strong>
          <span>{{ point.text }}</span>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-schedule {
  background: linear-gradient(
    180deg,
    transparent,
    var(--hs-bg-2) 50%,
    transparent
  );
}

.hs-schedule-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 24px 64px;
  align-items: end;

  .hs-lead {
    margin-top: 0;
  }
}

.hs-schedule-link {
  margin-top: 16px;
}

.hs-schedule-board {
  margin-top: clamp(40px, 5vw, 64px);
  padding: clamp(18px, 2.4vw, 28px);
  border-radius: var(--hs-radius-xl);
}

.hs-schedule-board-head {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 24px;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22px;
}

.hs-schedule-name {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 10px;
  align-items: center;
  font-weight: 600;

  i {
    width: 10px;
    height: 10px;
    border-radius: 3px;
    background: linear-gradient(135deg, var(--hs-blue), var(--hs-cyan));
  }

  small {
    color: var(--hs-dim);
    font-size: 11.5px;
    font-weight: 400;
  }
}

.hs-schedule-code {
  padding: 6px 12px;
  border: 1px solid rgb(0 212 255 / 25%);
  border-radius: 10px;
  background: rgb(0 212 255 / 6%);
  color: #bfefff;
  font-family: var(--hs-font-mono);
  font-size: 12px;
}

.hs-schedule-grid {
  display: grid;
  grid-template-columns: 54px repeat(7, minmax(0, 1fr));
  gap: 8px;
}

.hs-schedule-hours {
  position: relative;
  margin-top: 30px;

  span {
    position: absolute;
    right: 6px;
    color: var(--hs-dim);
    font-family: var(--hs-font-mono);
    font-size: 10.5px;
    transform: translateY(-50%);
  }
}

.hs-schedule-day {
  display: flex;
  flex-direction: column;
  gap: 10px;

  &.is-weekend .hs-schedule-track {
    background: repeating-linear-gradient(
      135deg,
      rgb(154 170 192 / 4%) 0 6px,
      transparent 6px 12px
    );
  }
}

.hs-schedule-day-name {
  height: 20px;
  color: var(--hs-muted);
  font-size: 12.5px;
  font-weight: 600;
  text-align: center;
}

.hs-schedule-track {
  position: relative;
  height: 260px;
  border: 1px solid var(--hs-line);
  border-radius: 12px;
  background: rgb(7 11 20 / 45%);
}

.hs-schedule-window {
  position: absolute;
  right: 4px;
  left: 4px;
  border: 1px solid rgb(0 212 255 / 30%);
  border-radius: 8px;
  background: linear-gradient(
    180deg,
    rgb(0 212 255 / 16%),
    rgb(54 124 255 / 10%)
  );
}

.hs-schedule-pin {
  position: absolute;
  left: 50%;
  width: 14px;
  height: 14px;
  border: 2px solid var(--hs-bg);
  border-radius: 50%;
  transform: translate(-50%, -50%);

  &.is-waiting {
    border: 2px dashed var(--hs-amber);
    background: transparent;
    box-shadow: none;
  }
}

.is-cyan {
  background: var(--hs-cyan);
  box-shadow: 0 0 14px var(--hs-cyan);
}

.is-violet {
  background: var(--hs-violet);
  box-shadow: 0 0 14px var(--hs-violet);
}

.is-blue {
  background: var(--hs-blue);
  box-shadow: 0 0 14px var(--hs-blue);
}

.hs-schedule-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 22px;
  margin-top: 18px;
  color: var(--hs-muted);
  font-size: 12.5px;

  span {
    display: inline-flex;
    gap: 8px;
    align-items: center;
  }

  i {
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }

  .is-window {
    border: 1px solid rgb(0 212 255 / 40%);
    border-radius: 3px;
    background: rgb(0 212 255 / 18%);
  }

  .is-waiting {
    border: 2px dashed var(--hs-amber);
  }
}

.hs-schedule-points {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 28px;
  margin: 44px 0 0;
  padding: 0;
  list-style: none;

  li {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-top: 18px;
    border-top: 1px solid var(--hs-line-strong);
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }

  svg {
    width: 24px;
    height: 24px;
    color: var(--hs-cyan);
  }

  strong {
    color: var(--hs-text);
    font-size: 16px;
    font-weight: 600;
  }
}

@media (width <= 1145px) {
  .hs-schedule-head {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-schedule-points {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 600px) {
  .hs-schedule-grid {
    grid-template-columns: 40px repeat(7, minmax(0, 1fr));
    gap: 4px;
  }

  .hs-schedule-hours span {
    right: 2px;
    font-size: 9px;
  }

  .hs-schedule-day-name {
    font-size: 11px;
  }

  .hs-schedule-track {
    height: 220px;
    border-radius: 8px;
  }

  .hs-schedule-window {
    right: 2px;
    left: 2px;
  }

  .hs-schedule-pin {
    width: 11px;
    height: 11px;
  }

  .hs-schedule-code {
    overflow-wrap: anywhere;
    font-size: 11px;
  }

  .hs-schedule-points {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
