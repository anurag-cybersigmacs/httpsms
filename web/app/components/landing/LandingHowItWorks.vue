<script setup lang="ts">
import { mdiArrowRight, mdiDownload, mdiCheckAll } from '@mdi/js'

const appStore = useAppStore()
</script>

<template>
  <section
    id="how-it-works"
    class="hs-section hs-how"
    aria-labelledby="how-title"
  >
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="How it works"
        heading-id="how-title"
        lead="Three steps take you from a spare Android phone to a programmable messaging endpoint that your own software can call."
      >
        From Android Device to
        <span class="hs-gradient-text">Powerful Messaging Infrastructure.</span>
      </LandingSectionHeading>

      <ol class="hs-how-steps">
        <li v-reveal class="hs-how-step">
          <div class="hs-how-marker" aria-hidden="true">01</div>
          <div class="hs-how-art" aria-hidden="true">
            <div class="hs-how-phone">
              <div class="hs-how-phone-screen">
                <span class="hs-how-logo">SMS</span>
                <span class="hs-how-field">API key</span>
                <span class="hs-how-field is-filled">••••••••••••3f9a</span>
                <span class="hs-how-button">Sign in</span>
              </div>
            </div>
          </div>
          <p class="hs-how-kicker">Step 01 · Connect your device</p>
          <h3>Install the app and sign in</h3>
          <p>
            Install the Android companion application and authenticate using
            your API key. Create a free account first and copy the key from
            Settings.
          </p>
          <div class="hs-how-links">
            <a :href="appStore.appData.appDownloadUrl" class="hs-link" download>
              <LandingIcon :path="mdiDownload" /> Download the Android app
            </a>
            <NuxtLink to="/login" class="hs-link">
              Create an account <LandingIcon :path="mdiArrowRight" />
            </NuxtLink>
          </div>
        </li>

        <li v-reveal="120" class="hs-how-step">
          <div class="hs-how-marker" aria-hidden="true">02</div>
          <div class="hs-how-art" aria-hidden="true">
            <div class="hs-how-code">
              <span class="hs-how-code-bar"><i /><i /><i /></span>
              <code>
                <b class="is-method">POST</b> /v1/messages/send<br />
                <b class="is-key">x-api-key:</b> ••••••<br />
                {<br />
                &nbsp;&nbsp;<b class="is-key">"to"</b>: "+1800…0100",<br />
                &nbsp;&nbsp;<b class="is-key">"content"</b>: "Hello!"<br />
                }
              </code>
            </div>
          </div>
          <p class="hs-how-kicker">Step 02 · Connect your application</p>
          <h3>Call the API from your stack</h3>
          <p>
            Integrate your application using the httpSMS API and configure
            messaging workflows: webhooks, send rates, schedules and more.
          </p>
          <div class="hs-how-links">
            <a
              :href="appStore.appData.documentationUrl"
              class="hs-link"
              target="_blank"
              rel="noopener"
            >
              Read the documentation <LandingIcon :path="mdiArrowRight" />
            </a>
          </div>
        </li>

        <li v-reveal="240" class="hs-how-step">
          <div class="hs-how-marker" aria-hidden="true">03</div>
          <div class="hs-how-art" aria-hidden="true">
            <div class="hs-how-chat">
              <span class="hs-how-bubble is-out">
                Your order has shipped 📦
                <small><LandingIcon :path="mdiCheckAll" /> Delivered</small>
              </span>
              <span class="hs-how-bubble is-in">Thanks! 🙌</span>
              <span class="hs-how-bubble is-out is-short">
                Anytime.
                <small><LandingIcon :path="mdiCheckAll" /> Sent</small>
              </span>
            </div>
          </div>
          <p class="hs-how-kicker">Step 03 · Start communicating</p>
          <h3>Send, receive and monitor</h3>
          <p>
            Send and receive SMS messages using your Android device, and follow
            every message from queued to delivered in the dashboard.
          </p>
          <div class="hs-how-links">
            <NuxtLink to="/login" class="hs-link">
              Start sending <LandingIcon :path="mdiArrowRight" />
            </NuxtLink>
          </div>
        </li>
      </ol>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-how {
  overflow: hidden;
}

.hs-how-steps {
  position: relative;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: clamp(20px, 3vw, 40px);
  margin: clamp(48px, 6vw, 80px) 0 0;
  padding: 0;
  list-style: none;

  &::before {
    position: absolute;
    top: 22px;
    right: 16%;
    left: 16%;
    height: 2px;
    background-image: linear-gradient(
      90deg,
      var(--hs-cyan) 0 50%,
      transparent 50% 100%
    );
    background-repeat: repeat-x;
    background-size: 14px 2px;
    opacity: 0.55;
    animation: hs-how-flow 1.4s linear infinite;
    content: '';
  }
}

.hs-how-step {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;

  h3 {
    margin: 8px 0 0;
    font-family: var(--hs-font-display);
    font-size: 1.45rem;
    font-weight: 600;
    letter-spacing: -0.02em;
  }

  > p:not(.hs-how-kicker) {
    max-width: 340px;
    margin: 12px 0 0;
    color: var(--hs-muted);
    line-height: 1.65;
  }
}

.hs-how-marker {
  position: relative;
  z-index: 1;
  display: grid;
  place-items: center;
  width: 46px;
  height: 46px;
  border: 1px solid rgb(0 212 255 / 55%);
  border-radius: 14px;
  background: radial-gradient(circle at 30% 20%, #133457, #0a1426);
  box-shadow:
    0 0 0 6px var(--hs-bg),
    0 0 28px rgb(0 212 255 / 45%);
  color: var(--hs-cyan);
  font-family: var(--hs-font-mono);
  font-size: 14px;
  font-weight: 600;
}

.hs-how-kicker {
  margin: 26px 0 0;
  color: var(--hs-cyan);
  font-family: var(--hs-font-mono);
  font-size: 11.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.hs-how-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 20px;
  justify-content: center;
  margin-top: 18px;
  font-size: 14.5px;
}

/* ------------------------------------------------------ 3D illustrations */

.hs-how-art {
  display: grid;
  place-items: center;
  width: 100%;
  height: 230px;
  margin-top: 26px;
  perspective: 900px;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-lg);
  background:
    radial-gradient(circle at 50% 110%, rgb(54 124 255 / 22%), transparent 60%),
    linear-gradient(180deg, rgb(16 28 48 / 80%), rgb(12 20 36 / 60%));
  transition: border-color 0.4s ease;

  > * {
    transition: transform 0.6s var(--hs-ease);
  }
}

.hs-how-step:hover .hs-how-art {
  border-color: rgb(0 212 255 / 35%);
}

.hs-how-phone {
  width: 112px;
  height: 196px;
  padding: 6px;
  border-radius: 22px;
  background: linear-gradient(145deg, #2b3c5c, #0d1628 60%);
  box-shadow:
    0 30px 40px -20px rgb(0 0 0 / 90%),
    inset 0 1px 0 rgb(255 255 255 / 18%);
  transform: rotateX(18deg) rotateY(-22deg) rotateZ(4deg);
}

.hs-how-step:hover .hs-how-phone {
  transform: rotateX(8deg) rotateY(-8deg) rotateZ(1deg) translateY(-6px);
}

.hs-how-phone-screen {
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: center;
  height: 100%;
  padding: 22px 10px 10px;
  border-radius: 17px;
  background: linear-gradient(180deg, #0f1b31, #091224);
}

.hs-how-logo {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  margin-bottom: 4px;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--hs-blue), var(--hs-cyan));
  color: #041022;
  font-size: 10px;
  font-weight: 700;
}

.hs-how-field {
  width: 100%;
  padding: 6px 7px;
  border: 1px solid rgb(154 170 192 / 22%);
  border-radius: 7px;
  color: var(--hs-dim);
  font-family: var(--hs-font-mono);
  font-size: 8px;
  text-align: left;

  &.is-filled {
    border-color: rgb(0 212 255 / 45%);
    color: var(--hs-text);
  }
}

.hs-how-button {
  width: 100%;
  margin-top: auto;
  padding: 7px;
  border-radius: 7px;
  background: var(--hs-blue);
  font-size: 9px;
  font-weight: 600;
}

.hs-how-code {
  width: min(270px, 86%);
  border: 1px solid rgb(154 170 192 / 20%);
  border-radius: 14px;
  background: #081122;
  box-shadow: 0 30px 50px -24px rgb(0 0 0 / 90%);
  text-align: left;
  transform: rotateX(20deg) rotateY(16deg) rotateZ(-3deg);

  code {
    display: block;
    padding: 14px 16px 16px;
    color: #c9d4e5;
    font-family: var(--hs-font-mono);
    font-size: 11.5px;
    line-height: 1.7;
    white-space: nowrap;
  }

  .is-method {
    color: var(--hs-green);
  }

  .is-key {
    color: #7fc8ff;
    font-weight: 500;
  }
}

.hs-how-step:hover .hs-how-code {
  transform: rotateX(8deg) rotateY(6deg) rotateZ(-1deg) translateY(-6px);
}

.hs-how-code-bar {
  display: flex;
  gap: 5px;
  padding: 10px 12px;
  border-bottom: 1px solid rgb(154 170 192 / 14%);

  i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: rgb(154 170 192 / 35%);
  }
}

.hs-how-chat {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: min(250px, 84%);
  transform: rotateX(16deg) rotateY(-14deg);
}

.hs-how-step:hover .hs-how-chat {
  transform: rotateX(6deg) rotateY(-4deg) translateY(-6px);
}

.hs-how-bubble {
  max-width: 85%;
  padding: 10px 14px;
  border-radius: 16px;
  font-size: 13px;
  line-height: 1.4;
  text-align: left;
  box-shadow: 0 16px 30px -18px rgb(0 0 0 / 90%);

  &.is-out {
    align-self: flex-end;
    border-bottom-right-radius: 5px;
    background: linear-gradient(135deg, #3f86ff, #2a63db);
  }

  &.is-in {
    align-self: flex-start;
    border-bottom-left-radius: 5px;
    background: #1b2a45;
  }

  small {
    display: flex;
    gap: 3px;
    align-items: center;
    justify-content: flex-end;
    margin-top: 4px;
    color: rgb(255 255 255 / 75%);
    font-size: 10px;

    svg {
      width: 13px;
      height: 13px;
      color: #9ff0ff;
    }
  }
}

@keyframes hs-how-flow {
  to {
    background-position: 28px 0;
  }
}

@media (width <= 840px) {
  .hs-how-steps {
    grid-template-columns: minmax(0, 1fr);
    gap: 56px;

    &::before {
      top: 0;
      right: auto;
      bottom: 0;
      left: 22px;
      width: 2px;
      height: auto;
      background-image: linear-gradient(
        180deg,
        var(--hs-cyan) 0 50%,
        transparent 50% 100%
      );
      background-repeat: repeat-y;
      background-size: 2px 14px;
      animation-name: hs-how-flow-y;
    }
  }

  .hs-how-step {
    align-items: flex-start;
    padding-left: 66px;
    text-align: left;

    > p:not(.hs-how-kicker) {
      max-width: none;
    }
  }

  .hs-how-marker {
    position: absolute;
    top: 0;
    left: 0;
  }

  .hs-how-art {
    margin-top: 0;
  }

  .hs-how-links {
    justify-content: flex-start;
  }
}

@keyframes hs-how-flow-y {
  to {
    background-position: 0 28px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-how-steps::before {
    animation: none;
  }
}
</style>
