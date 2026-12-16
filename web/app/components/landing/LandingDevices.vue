<script setup lang="ts">
import {
  mdiArrowRight,
  mdiCellphoneKey,
  mdiKeyChainVariant,
  mdiTune,
  mdiAccessPointNetwork,
  mdiShieldAccountOutline,
} from '@mdi/js'

const phones = [
  { name: 'Store front', sim: 'SIM 1', key: 'pk_••••a41c', online: true },
  { name: 'Support line', sim: 'SIM 2', key: 'pk_••••9e07', online: true },
  { name: 'Backup line', sim: 'SIM 1', key: 'pk_••••77d2', online: false },
]

const points = [
  {
    icon: mdiCellphoneKey,
    title: 'Independent device registration',
    text: 'Each phone signs in on its own and keeps its own message history.',
  },
  {
    icon: mdiKeyChainVariant,
    title: 'Unique phone API keys',
    text: 'Create a pk_ key per phone, and revoke one without touching the rest.',
  },
  {
    icon: mdiShieldAccountOutline,
    title: 'Isolated credentials',
    text: 'Phone keys only work on the endpoints the Android app needs, so your account key stays on your servers.',
  },
  {
    icon: mdiTune,
    title: 'Per-device settings',
    text: 'Send rate, SIM, retries and send schedule are configured phone by phone.',
  },
  {
    icon: mdiAccessPointNetwork,
    title: 'Device availability',
    text: 'Heartbeats show which phones are online, right in the dashboard.',
  },
]
</script>

<template>
  <section
    id="devices"
    class="hs-section hs-devices"
    aria-labelledby="devices-title"
  >
    <div class="hs-container hs-devices-layout">
      <div class="hs-devices-copy">
        <LandingSectionHeading
          eyebrow="F · Multi-device management"
          heading-id="devices-title"
          tone="violet"
          lead="Connect multiple Android devices independently with their own API credentials. Send from the number that fits the conversation."
        >
          One Platform.
          <span class="hs-gradient-text">Multiple Android Devices.</span>
        </LandingSectionHeading>
        <a
          v-reveal="60"
          href="https://docs.httpsms.com/features/phone-api-keys"
          class="hs-link hs-devices-link"
          target="_blank"
          rel="noopener"
        >
          Phone API keys documentation <LandingIcon :path="mdiArrowRight" />
        </a>
      </div>

      <div v-reveal="100" class="hs-devices-stage" aria-hidden="true">
        <div
          v-for="(phone, index) in phones"
          :key="phone.key"
          class="hs-devices-phone"
          :style="{ '--i': index }"
        >
          <div class="hs-devices-screen">
            <span
              class="hs-devices-status"
              :class="{ 'is-off': !phone.online }"
            >
              <i />{{ phone.online ? 'Online' : 'Offline' }}
            </span>
            <strong>{{ phone.name }}</strong>
            <span class="hs-devices-meta">{{ phone.sim }}</span>
            <code>{{ phone.key }}</code>
            <span class="hs-devices-bars">
              <i v-for="bar in 4" :key="bar" :style="{ '--h': bar }" />
            </span>
          </div>
        </div>
      </div>

      <ul class="hs-devices-points">
        <li
          v-for="(point, index) in points"
          :key="point.title"
          v-reveal="index * 60"
        >
          <span class="hs-devices-icon"
            ><LandingIcon :path="point.icon"
          /></span>
          <span>
            <strong>{{ point.title }}</strong>
            {{ point.text }}
          </span>
        </li>
      </ul>
    </div>
    <p class="hs-container hs-devices-note">
      Each phone is addressed by its own number. Messages are not balanced
      across phones automatically, so you choose the sender on every request.
    </p>
  </section>
</template>

<style scoped lang="scss">
.hs-devices-layout {
  display: grid;
  grid-template-areas:
    'copy stage'
    'points stage';
  grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr);
  gap: 32px clamp(40px, 6vw, 96px);
  align-items: start;
}

.hs-devices-copy {
  grid-area: copy;
}

.hs-devices-link {
  margin-top: 20px;
}

.hs-devices-stage {
  position: relative;
  display: flex;
  grid-area: stage;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 520px;
  perspective: 1600px;
  transform-style: preserve-3d;

  &::before {
    position: absolute;
    bottom: 8%;
    left: 50%;
    width: 80%;
    height: 80px;
    border-radius: 50%;
    background: radial-gradient(
      ellipse,
      rgb(137 91 255 / 35%),
      transparent 70%
    );
    filter: blur(20px);
    transform: translateX(-50%);
    content: '';
  }
}

.hs-devices-phone {
  --offset: calc((var(--i) - 1) * 1);

  position: absolute;
  width: 190px;
  height: 380px;
  padding: 8px;
  border-radius: 34px;
  background: linear-gradient(150deg, #33466a, #0c1527 55%, #1a2742);
  box-shadow:
    0 50px 80px -40px rgb(0 0 0 / 95%),
    inset 0 1px 0 rgb(255 255 255 / 20%);
  transform: translateX(calc(var(--offset) * 150px))
    translateZ(calc((1 - var(--i)) * 40px - 40px))
    rotateY(calc(var(--offset) * -16deg));
  transition: transform 0.9s var(--hs-ease);

  &:nth-child(2) {
    z-index: 2;
    transform: translateZ(40px) translateY(-18px);
  }
}

.hs-devices-stage:hover .hs-devices-phone:not(:nth-child(2)) {
  transform: translateX(calc(var(--offset) * 175px))
    translateZ(calc((1 - var(--i)) * 40px - 60px))
    rotateY(calc(var(--offset) * -22deg));
}

/* The centre phone covers the left edge of the right-hand phone, so its
   content is mirrored to the right edge. */
.hs-devices-phone:nth-child(3) .hs-devices-screen {
  align-items: flex-end;
  text-align: right;

  .hs-devices-status {
    align-self: flex-end;
  }
}

.hs-devices-screen {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
  padding: 40px 18px 20px;
  border-radius: 27px;
  background:
    radial-gradient(circle at 50% 0%, rgb(54 124 255 / 25%), transparent 60%),
    linear-gradient(180deg, #101c33, #070d1b);

  strong {
    margin-top: 10px;
    font-family: var(--hs-font-display);
    font-size: 18px;
    font-weight: 600;
  }

  code {
    margin-top: auto;
    padding: 8px 10px;
    border: 1px solid rgb(137 91 255 / 35%);
    border-radius: 10px;
    background: rgb(137 91 255 / 10%);
    color: #cdbbff;
    font-family: var(--hs-font-mono);
    font-size: 12px;
  }
}

.hs-devices-status {
  display: inline-flex;
  align-self: flex-start;
  gap: 6px;
  align-items: center;
  padding: 4px 10px;
  border-radius: 999px;
  background: rgb(46 230 166 / 12%);
  color: var(--hs-green);
  font-size: 11.5px;
  font-weight: 600;

  i {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: currentcolor;
    box-shadow: 0 0 10px currentcolor;
  }

  &.is-off {
    background: rgb(255 107 133 / 12%);
    color: var(--hs-red);
  }
}

.hs-devices-meta {
  color: var(--hs-muted);
  font-family: var(--hs-font-mono);
  font-size: 12px;
}

.hs-devices-bars {
  display: flex;
  gap: 4px;
  align-items: flex-end;
  height: 18px;

  i {
    width: 5px;
    height: calc(var(--h) * 4px);
    border-radius: 2px;
    background: var(--hs-cyan);
    opacity: 0.8;
  }
}

.hs-devices-points {
  display: grid;
  grid-area: points;
  gap: 4px;
  margin: 0;
  padding: 0;
  list-style: none;

  li {
    display: flex;
    gap: 16px;
    align-items: flex-start;
    padding: 14px 0;
    border-bottom: 1px solid var(--hs-line);
    color: var(--hs-muted);
    font-size: 14.5px;
    line-height: 1.6;
  }

  li:last-child {
    border-bottom: 0;
  }

  strong {
    display: block;
    color: var(--hs-text);
    font-weight: 600;
  }
}

.hs-devices-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 40px;
  height: 40px;
  border: 1px solid rgb(137 91 255 / 30%);
  border-radius: 12px;
  background: rgb(137 91 255 / 10%);
  color: #c3b0ff;

  svg {
    width: 20px;
    height: 20px;
  }
}

.hs-devices-note {
  margin-top: 28px;
  color: var(--hs-dim);
  font-size: 13px;
}

@media (width <= 1145px) {
  .hs-devices-layout {
    grid-template-areas:
      'copy'
      'stage'
      'points';
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-devices-stage {
    min-height: 460px;
  }
}

@media (width <= 600px) {
  .hs-devices-stage {
    min-height: 380px;
  }

  .hs-devices-phone {
    width: 150px;
    height: 300px;
    transform: translateX(calc(var(--offset) * 96px))
      translateZ(calc((1 - var(--i)) * 40px - 40px))
      rotateY(calc(var(--offset) * -16deg));
  }

  .hs-devices-stage:hover .hs-devices-phone:not(:nth-child(2)) {
    transform: translateX(calc(var(--offset) * 96px))
      translateZ(calc((1 - var(--i)) * 40px - 40px))
      rotateY(calc(var(--offset) * -16deg));
  }

  .hs-devices-screen {
    padding: 30px 12px 14px;

    strong {
      font-size: 15px;
    }

    code {
      font-size: 10.5px;
    }
  }
}
</style>
