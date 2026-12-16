<script setup lang="ts">
import { mdiCheckCircle, mdiGift, mdiLightbulbOn60 } from '@mdi/js'

// Shown only when billing is enabled (hosted httpSMS). Self-hosted
// deployments have no plans or limits, so the page hides this section.
const { lgAndUp, mdAndUp } = useVDisplay()

const yearlyPricing = ref(false)
const pricing = ref(0)

const pricingLabels = ['10K', '20K', '50K', '100K', '200K']
const pricingLabelsFull = ['10,000', '20,000', '50,000', '100,000', '200,000']

const planMessages = computed(() => pricingLabelsFull[pricing.value])
const planMonthlyPrice = computed(() => [20, 35, 89, 175, 350][pricing.value])
const planYearlyPrice = computed(
  () => [200, 350, 1068, 2100, 4200][pricing.value],
)
const planYearlyMonthlyPrice = computed(
  () => [16.66, 29.16, 89, 175, 350][pricing.value],
)
</script>

<template>
  <section
    id="pricing"
    class="hs-section hs-pricing"
    aria-labelledby="pricing-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="Pricing"
        heading-id="pricing-title"
        lead="Most of the httpSMS features are completely free, but if you want a little extra, you can go pro."
      >
        Simple plans that grow with you
      </LandingSectionHeading>

      <div class="hs-pricing-toggle">
        <span :class="{ 'is-dim': yearlyPricing }">Monthly</span>
        <VSwitch
          v-model="yearlyPricing"
          color="primary"
          hide-details
          density="compact"
          aria-label="Yearly pricing"
        />
        <span :class="{ 'is-dim': !yearlyPricing }">
          Yearly
          <VChip color="primary" size="small" class="ml-1">
            <VIcon start :icon="mdiGift" size="small" />
            2 months free
          </VChip>
        </span>
      </div>

      <VSlider
        v-model="pricing"
        class="mt-8"
        :tick-labels="lgAndUp ? pricingLabelsFull : pricingLabels"
        :max="4"
        step="1"
        color="primary"
        thumb-color="primary"
        thumb-label="always"
        thumb-size="16"
        tick-size="8"
        show-ticks="always"
      >
        <template #thumb-label>
          {{ pricingLabels[pricing] }}
        </template>
      </VSlider>

      <div class="hs-pricing-grid">
        <article class="hs-pricing-plan">
          <h3>Free</h3>
          <p class="hs-pricing-desc">
            Try sending and receiving SMS on your hobby websites and
            experiments.
          </p>
          <p class="hs-pricing-price"><span>$0</span></p>
          <p class="hs-pricing-sub">No credit card required</p>
          <NuxtLink to="/login" class="hs-btn hs-btn-ghost"
            >Get Started</NuxtLink
          >
          <ul class="hs-check-list">
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Send or receive up to <b>200</b> SMS/month</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Offline notifications for your phone</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Forward received messages via webhook</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Basic email support</span>
            </li>
          </ul>
        </article>

        <article class="hs-pricing-plan is-featured">
          <h3>Pro</h3>
          <p class="hs-pricing-desc">
            Send and receive more SMS messages like a pro with advanced
            features.
          </p>
          <p v-if="!yearlyPricing" class="hs-pricing-price">
            <span>$10</span>/month
          </p>
          <p v-else class="hs-pricing-price"><span>$100</span>/year</p>
          <p v-if="!yearlyPricing" class="hs-pricing-sub">
            or <b>$100</b> per year
          </p>
          <p v-else class="hs-pricing-sub">or <b>$8.33</b> per month</p>
          <NuxtLink to="/login" class="hs-btn hs-btn-primary">
            Try For Free
          </NuxtLink>
          <ul class="hs-check-list">
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Send or receive up to <b>5,000</b> SMS/month</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Offline notifications for your phone</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Forward received messages via webhook</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Priority support</span>
            </li>
          </ul>
        </article>

        <article class="hs-pricing-plan">
          <h3>{{ pricingLabels[pricing] }} Plan</h3>
          <p class="hs-pricing-desc">
            Send and receive up to {{ planMessages }} SMS messages like a power
            user.
          </p>
          <p v-if="!yearlyPricing" class="hs-pricing-price">
            <span>${{ planMonthlyPrice }}</span
            >/month
          </p>
          <p v-else class="hs-pricing-price">
            <span>${{ planYearlyPrice }}</span
            >/year
          </p>
          <p v-if="!yearlyPricing" class="hs-pricing-sub">
            or <b>${{ planYearlyPrice }}</b> per year
          </p>
          <p v-else class="hs-pricing-sub">
            or <b>${{ planYearlyMonthlyPrice }}</b> per month
          </p>
          <NuxtLink to="/login" class="hs-btn hs-btn-ghost">
            Try For Free
          </NuxtLink>
          <ul class="hs-check-list">
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span
                >Send or receive up to
                <b>{{ pricingLabels[pricing] }}</b> SMS/month</span
              >
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Offline notifications for your phone</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Forward received messages via webhook</span>
            </li>
            <li>
              <VIcon :icon="mdiCheckCircle" />
              <span>Priority support</span>
            </li>
          </ul>
        </article>
      </div>

      <VAlert
        class="mt-8"
        color="info"
        :icon="mdAndUp ? mdiLightbulbOn60 : undefined"
        :prominent="mdAndUp"
        variant="tonal"
      >
        Feel free to <a href="mailto:arnold@httpsms.com">contact us</a> if you
        need a bigger plan, or if you want us to install the httpSMS API on your
        dedicated server. If you would still like to support us, please donate
        via
        <a href="https://github.com/sponsors/NdoleStudio">GitHub Sponsors</a>💖
      </VAlert>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-pricing-toggle {
  display: flex;
  gap: 14px;
  align-items: center;
  justify-content: center;
  margin-top: 32px;
  font-size: 1.1rem;
  font-weight: 600;

  .is-dim {
    color: var(--hs-dim);
  }
}

.hs-pricing-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
  margin-top: 24px;
}

.hs-pricing-plan {
  display: flex;
  flex-direction: column;
  padding: 28px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-lg);
  background: var(--hs-card);

  &.is-featured {
    border-color: rgb(0 212 255 / 45%);
    background:
      radial-gradient(circle at 50% 0%, rgb(0 212 255 / 14%), transparent 60%),
      var(--hs-card);
  }

  h3 {
    margin: 0;
    font-family: var(--hs-font-display);
    font-size: 1.8rem;
    font-weight: 600;
    text-align: center;
  }

  .hs-btn {
    width: 100%;
    margin-top: 18px;
  }

  .hs-check-list {
    margin-top: 24px;
  }

  .hs-check-list :deep(.v-icon) {
    color: var(--hs-cyan);
  }
}

.hs-pricing-desc {
  margin: 10px 0 0;
  color: var(--hs-muted);
  text-align: center;
}

.hs-pricing-price {
  margin: 18px 0 0;
  color: var(--hs-muted);
  text-align: center;

  span {
    color: var(--hs-text);
    font-family: var(--hs-font-display);
    font-size: 2.6rem;
    font-weight: 600;
  }
}

.hs-pricing-sub {
  margin: 4px 0 0;
  color: var(--hs-dim);
  text-align: center;
}

@media (width <= 1145px) {
  .hs-pricing-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
