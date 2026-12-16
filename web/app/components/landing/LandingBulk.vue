<script setup lang="ts">
import {
  mdiFileDelimitedOutline,
  mdiMicrosoftExcel,
  mdiArrowRight,
  mdiCheckCircleOutline,
} from '@mdi/js'

const rows = [
  ['+1800•••0199', '+1415•••2671', 'Hi Ana, your table is ready', '—'],
  ['+1800•••0199', '+1646•••0934', 'Hi Leo, your table is ready', '09:00'],
  ['+1800•••0199', '+1312•••7781', 'Hi Mei, your table is ready', '09:00'],
  ['+1800•••0199', '+1206•••4410', 'Hi Sam, your table is ready', '12:30'],
  ['+1800•••0199', '+1702•••1958', 'Hi Noor, your table is ready', '12:30'],
]

const progress = [
  { label: 'Delivered', value: 62, tone: 'green' },
  { label: 'Sent', value: 21, tone: 'cyan' },
  { label: 'Pending', value: 14, tone: 'blue' },
  { label: 'Failed', value: 3, tone: 'red' },
]
</script>

<template>
  <section
    id="bulk-sms"
    class="hs-section hs-bulk"
    aria-labelledby="bulk-title"
  >
    <div class="hs-container hs-bulk-layout">
      <div class="hs-bulk-copy">
        <LandingSectionHeading
          eyebrow="A · Bulk SMS campaigns"
          heading-id="bulk-title"
          lead="Import CSV and Excel files, configure recipients, personalize messages and manage bulk SMS campaigns through a simple interface."
        >
          Reach Thousands.
          <span class="hs-gradient-text"
            >Without Writing a Single Line of Code.</span
          >
        </LandingSectionHeading>

        <ul v-reveal="80" class="hs-check-list hs-bulk-list">
          <li>
            <LandingIcon :path="mdiCheckCircleOutline" />
            <span
              ><strong>CSV import and Excel templates.</strong> Fill in a
              template and upload up to 1,000 recipients at once.</span
            >
          </li>
          <li>
            <LandingIcon :path="mdiCheckCircleOutline" />
            <span
              ><strong>Personalised messages.</strong> Every row carries its own
              text, so each recipient gets their own message.</span
            >
          </li>
          <li>
            <LandingIcon :path="mdiCheckCircleOutline" />
            <span
              ><strong>Recipient management.</strong> Keep an address book in
              Contacts and import it from CSV.</span
            >
          </li>
          <li>
            <LandingIcon :path="mdiCheckCircleOutline" />
            <span
              ><strong>Sending queue and campaign progress.</strong> Messages
              respect your phone's send rate, and the Bulk Messages page tracks
              pending, sent, delivered and failed counts for recent
              uploads.</span
            >
          </li>
        </ul>

        <div v-reveal="140" class="hs-bulk-actions">
          <a
            class="hs-btn hs-btn-ghost hs-btn-sm"
            download
            href="/templates/httpsms-bulk.csv"
          >
            <LandingIcon :path="mdiFileDelimitedOutline" /> CSV template
          </a>
          <a
            class="hs-btn hs-btn-ghost hs-btn-sm"
            download
            href="/templates/httpsms-bulk.xlsx"
          >
            <LandingIcon :path="mdiMicrosoftExcel" /> Excel template
          </a>
          <NuxtLink
            to="/blog/how-to-send-sms-messages-from-excel"
            class="hs-link"
          >
            Read the guide <LandingIcon :path="mdiArrowRight" />
          </NuxtLink>
        </div>
      </div>

      <figure v-reveal="120" class="hs-bulk-visual" aria-hidden="true">
        <div class="hs-bulk-sheet hs-glass">
          <div class="hs-bulk-sheet-bar">
            <span class="hs-bulk-file">
              <LandingIcon :path="mdiMicrosoftExcel" /> spring-campaign.xlsx
            </span>
            <span class="hs-bulk-badge">5 of 1,000 rows</span>
          </div>
          <div class="hs-bulk-table">
            <div class="hs-bulk-row is-head">
              <span>FromPhoneNumber</span>
              <span>ToPhoneNumber</span>
              <span>Content</span>
              <span>SendTime</span>
            </div>
            <div
              v-for="(row, index) in rows"
              :key="index"
              class="hs-bulk-row"
              :style="{ '--i': index }"
            >
              <span v-for="(cell, cellIndex) in row" :key="cellIndex">{{
                cell
              }}</span>
            </div>
          </div>
        </div>

        <div class="hs-bulk-progress hs-glass">
          <div class="hs-bulk-progress-head">
            <strong>Bulk upload progress</strong>
            <span class="hs-mono">sample data</span>
          </div>
          <div class="hs-bulk-bar">
            <i
              v-for="item in progress"
              :key="item.label"
              :class="`is-${item.tone}`"
              :style="{ width: `${item.value}%` }"
            />
          </div>
          <ul>
            <li v-for="item in progress" :key="item.label">
              <i :class="`is-${item.tone}`" />{{ item.label }}
            </li>
          </ul>
        </div>
        <figcaption class="hs-sr-only">
          Preview of a bulk upload with sample data
        </figcaption>
      </figure>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-bulk-layout {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  gap: clamp(40px, 6vw, 96px);
  align-items: center;
}

.hs-bulk-list {
  margin-top: 32px;
}

.hs-bulk-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 18px;
  align-items: center;
  margin-top: 32px;
}

.hs-bulk-visual {
  position: relative;
  margin: 0;
  padding-bottom: 90px;
  perspective: 1400px;
}

.hs-bulk-sheet {
  overflow: hidden;
  border-radius: var(--hs-radius-lg);
  transform: rotateY(-10deg) rotateX(6deg);
  transform-origin: left center;
  transition: transform 0.8s var(--hs-ease);
}

.hs-bulk-visual:hover .hs-bulk-sheet {
  transform: rotateY(-4deg) rotateX(2deg);
}

.hs-bulk-sheet-bar {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  border-bottom: 1px solid var(--hs-line);
  background: rgb(7 11 20 / 45%);
}

.hs-bulk-file {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  font-size: 13.5px;
  font-weight: 600;

  svg {
    width: 18px;
    height: 18px;
    color: var(--hs-green);
  }
}

.hs-bulk-badge {
  padding: 4px 10px;
  border-radius: 999px;
  background: rgb(0 212 255 / 10%);
  color: var(--hs-cyan);
  font-family: var(--hs-font-mono);
  font-size: 11px;
}

.hs-bulk-table {
  font-family: var(--hs-font-mono);
  font-size: 12px;
}

.hs-bulk-row {
  display: grid;
  grid-template-columns: 1.1fr 1.1fr 1.9fr 0.7fr;
  border-bottom: 1px solid rgb(154 170 192 / 8%);

  span {
    overflow: hidden;
    padding: 11px 14px;
    color: #c4cfe0;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  span + span {
    border-left: 1px solid rgb(154 170 192 / 8%);
  }

  &.is-head {
    background: rgb(0 212 255 / 5%);

    span {
      color: var(--hs-cyan);
      font-size: 11px;
      font-weight: 500;
    }
  }
}

.hs-bulk-visual.hs-reveal:not(.is-revealed) .hs-bulk-row:not(.is-head) {
  opacity: 0;
}

.hs-bulk-visual.is-revealed .hs-bulk-row:not(.is-head) {
  animation: hs-bulk-row 0.8s var(--hs-ease) both;
  animation-delay: calc(var(--i, 0) * 90ms + 250ms);
}

.hs-bulk-progress {
  position: absolute;
  right: -12px;
  bottom: 0;
  width: min(360px, 80%);
  padding: 18px 20px;
  border-radius: var(--hs-radius);
  box-shadow: 0 40px 80px -30px rgb(0 0 0 / 95%);
  animation: hs-float 7s ease-in-out infinite;

  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 16px;
    margin: 12px 0 0;
    padding: 0;
    color: var(--hs-muted);
    font-size: 12px;
    list-style: none;
  }

  li {
    display: inline-flex;
    gap: 6px;
    align-items: center;
  }

  li i {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }
}

.hs-bulk-progress-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: 13.5px;

  span {
    color: var(--hs-dim);
    font-size: 10.5px;
  }
}

.hs-bulk-bar {
  display: flex;
  gap: 3px;
  height: 10px;
  margin-top: 14px;

  i {
    border-radius: 3px;
  }
}

.is-green {
  background: var(--hs-green);
}

.is-cyan {
  background: var(--hs-cyan);
}

.is-blue {
  background: var(--hs-blue);
}

.is-red {
  background: var(--hs-red);
}

@keyframes hs-bulk-row {
  from {
    opacity: 0;
    transform: translateX(16px);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

@media (width <= 1145px) {
  .hs-bulk-layout {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (width <= 600px) {
  .hs-bulk-row {
    grid-template-columns: 1fr 1.5fr;

    span:nth-child(1),
    span:nth-child(4) {
      display: none;
    }

    span:nth-child(3) {
      border-left: 1px solid rgb(154 170 192 / 8%);
    }
  }

  .hs-bulk-sheet {
    transform: none;
  }

  .hs-bulk-progress {
    right: 0;
    width: 92%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-bulk-visual.is-revealed .hs-bulk-row:not(.is-head),
  .hs-bulk-progress {
    animation: none;
  }
}
</style>
