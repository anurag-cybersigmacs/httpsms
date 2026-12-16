<script setup lang="ts">
// Every figure here is a property of the software (limits and settings in the
// source code), not a usage or customer statistic.
const facts = [
  {
    value: 1000,
    suffix: '',
    label: 'Recipients per bulk upload',
    detail: 'CSV or Excel',
  },
  {
    value: 8,
    suffix: '',
    label: 'Webhook event types',
    detail: 'Sent, delivered, received…',
  },
  {
    value: 256,
    suffix: '-bit',
    label: 'AES end-to-end encryption',
    detail: 'Optional, per message',
  },
  {
    value: 20,
    suffix: ' days',
    label: 'Maximum scheduling window',
    detail: 'send_at · SendTime',
  },
  {
    value: 15,
    suffix: ' min',
    label: 'Phone heartbeat interval',
    detail: 'Offline alerts by email',
  },
  {
    value: 9,
    suffix: '+',
    label: 'Minimum Android version',
    detail: 'Android 9 (Pie)',
  },
]
</script>

<template>
  <section class="hs-facts" aria-labelledby="facts-title">
    <div class="hs-container">
      <div v-reveal class="hs-facts-head">
        <h2 id="facts-title" class="hs-facts-title">
          Built on numbers you can verify
        </h2>
        <p>
          These figures come from the open-source code itself: real limits and
          defaults, not marketing estimates.
        </p>
      </div>
      <dl class="hs-facts-grid">
        <div
          v-for="(fact, index) in facts"
          :key="fact.label"
          v-reveal="index * 70"
          class="hs-fact"
        >
          <dt>{{ fact.label }}</dt>
          <dd>
            <span class="hs-fact-value">
              <LandingCounter :value="fact.value" /><span
                v-if="fact.suffix"
                class="hs-fact-suffix"
                >{{ fact.suffix }}</span
              >
            </span>
            <span class="hs-fact-detail">{{ fact.detail }}</span>
          </dd>
        </div>
      </dl>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-facts {
  position: relative;
  padding: clamp(56px, 7vw, 96px) 0;
  border-block: 1px solid var(--hs-line);
  background:
    radial-gradient(
      ellipse 60% 120% at 50% 0%,
      rgb(54 124 255 / 9%),
      transparent 70%
    ),
    var(--hs-bg-2);
}

.hs-facts-head {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 48px;
  align-items: flex-end;
  justify-content: space-between;
  margin-bottom: 40px;

  p {
    max-width: 440px;
    margin: 0;
    color: var(--hs-muted);
    line-height: 1.65;
  }
}

.hs-facts-title {
  margin: 0;
  font-family: var(--hs-font-display);
  font-size: clamp(1.6rem, 1.2rem + 1.4vw, 2.3rem);
  font-weight: 600;
  letter-spacing: -0.03em;
}

.hs-facts-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  margin: 0;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-lg);
  background: rgb(7 11 20 / 50%);
}

.hs-fact {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 28px 22px;

  & + & {
    border-left: 1px solid var(--hs-line);
  }

  dt {
    order: 2;
    color: #c9d4e5;
    font-size: 14px;
    font-weight: 500;
    line-height: 1.4;
  }

  /* The value sits above its label and the detail below it. */
  dd {
    display: contents;
  }
}

.hs-fact-value {
  background: linear-gradient(180deg, #fff 20%, #8fb6ff 120%);
  background-clip: text;
  color: transparent;
  font-family: var(--hs-font-display);
  order: 1;
  margin-bottom: 4px;
  font-size: clamp(2rem, 1.4rem + 1.4vw, 2.7rem);
  font-weight: 600;
  line-height: 1;
  letter-spacing: -0.04em;
  white-space: nowrap;
}

.hs-fact-suffix {
  margin-left: 2px;
  font-size: 0.5em;
  letter-spacing: -0.01em;
}

.hs-fact-detail {
  order: 3;
  color: var(--hs-dim);
  font-family: var(--hs-font-mono);
  font-size: 11.5px;
}

@media (width <= 1145px) {
  .hs-facts-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .hs-fact:nth-child(4) {
    border-left: 0;
  }

  .hs-fact:nth-child(n + 4) {
    border-top: 1px solid var(--hs-line);
  }
}

@media (width <= 600px) {
  .hs-facts-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .hs-fact {
    padding: 22px 18px;
  }

  .hs-fact:nth-child(odd) {
    border-left: 0;
  }

  .hs-fact:nth-child(4) {
    border-left: 1px solid var(--hs-line);
  }

  .hs-fact:nth-child(n + 3) {
    border-top: 1px solid var(--hs-line);
  }
}
</style>
