<script setup lang="ts">
// A lightweight CSS 3D phone, used while the WebGL hero loads, when WebGL is
// unavailable, and as decoration in the final call to action.
withDefaults(
  defineProps<{
    tilt?: number
    floating?: boolean
  }>(),
  { tilt: -18, floating: true },
)
</script>

<template>
  <div
    class="hs-phone-art"
    :class="{ 'is-floating': floating }"
    :style="{ '--tilt': `${tilt}deg` }"
    aria-hidden="true"
  >
    <div class="hs-phone-art-body">
      <div class="hs-phone-art-screen">
        <div class="hs-phone-art-island" />
        <div class="hs-phone-art-header">
          <span class="hs-phone-art-avatar">SMS</span>
          <span>
            <strong>SigmaMsg Gateway</strong>
            <small><i /> Online · SIM 1</small>
          </span>
        </div>
        <div class="hs-phone-art-chat">
          <p class="is-out">Your verification code is 482913</p>
          <p class="is-in">Got it, thank you!</p>
          <p class="is-out">Order #2048 has shipped.</p>
        </div>
        <div class="hs-phone-art-queue">
          <span>Sending queue</span>
          <span class="hs-phone-art-bar"><i /></span>
        </div>
      </div>
    </div>
    <div class="hs-phone-art-shadow" />
  </div>
</template>

<style scoped lang="scss">
.hs-phone-art {
  --tilt: -18deg;

  position: relative;
  width: min(250px, 62vw);
  aspect-ratio: 9 / 18.6;
  perspective: 1400px;
}

.hs-phone-art.is-floating .hs-phone-art-body {
  animation: hs-phone-bob 6s ease-in-out infinite;
}

.hs-phone-art-body {
  position: absolute;
  inset: 0;
  padding: 7px;
  border-radius: 38px;
  background: linear-gradient(
    140deg,
    #2a3854 0%,
    #0d1526 38%,
    #070b14 70%,
    #1d2a44 100%
  );
  box-shadow:
    inset 0 0 0 1px rgb(255 255 255 / 9%),
    inset 0 0 0 3px #05080f,
    0 50px 90px -30px rgb(0 0 0 / 90%),
    -18px 0 60px -30px rgb(0 212 255 / 55%),
    24px 10px 70px -30px rgb(137 91 255 / 45%);
  transform: rotateY(var(--tilt)) rotateX(6deg);
  transform-style: preserve-3d;
}

.hs-phone-art-screen {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  padding: 34px 12px 12px;
  border-radius: 31px;
  background:
    radial-gradient(
      120% 50% at 80% 0%,
      rgb(0 212 255 / 18%) 0%,
      rgb(0 212 255 / 0%) 60%
    ),
    linear-gradient(180deg, #0e1c34 0%, #060b15 100%);
  font-size: 10px;
}

.hs-phone-art-island {
  position: absolute;
  top: 10px;
  left: 50%;
  width: 62px;
  height: 18px;
  border-radius: 10px;
  background: #000;
  transform: translateX(-50%);
}

.hs-phone-art-header {
  display: flex;
  gap: 8px;
  align-items: center;
  padding-bottom: 10px;
  border-bottom: 1px solid rgb(154 170 192 / 16%);
  color: var(--hs-text, #f5f8ff);

  strong {
    display: block;
    font-size: 11.5px;
  }

  small {
    display: flex;
    gap: 4px;
    align-items: center;
    color: var(--hs-muted, #9aaac0);
    font-size: 9px;
  }

  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #2ee6a6;
  }
}

.hs-phone-art-avatar {
  display: grid;
  flex: none;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: linear-gradient(135deg, #367cff, #00d4ff);
  color: #04101f;
  font-size: 8px;
  font-weight: 800;
  place-items: center;
}

.hs-phone-art-chat {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 7px;
  justify-content: flex-end;
  padding: 10px 0;

  p {
    max-width: 78%;
    margin: 0;
    padding: 7px 10px;
    border-radius: 12px;
    line-height: 1.35;
  }

  .is-out {
    align-self: flex-end;
    background: linear-gradient(135deg, #4d8cff, #00c8f5);
    color: #03101f;
    font-weight: 500;
  }

  .is-in {
    align-self: flex-start;
    background: #17263f;
    color: #e8eefc;
  }
}

.hs-phone-art-queue {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 9px 11px;
  border: 1px solid rgb(0 212 255 / 32%);
  border-radius: 14px;
  background: rgb(16 28 48 / 95%);
  color: #f5f8ff;
  font-size: 9.5px;
  font-weight: 600;
}

.hs-phone-art-bar {
  position: relative;
  width: 54px;
  height: 6px;
  overflow: hidden;
  border-radius: 4px;
  background: rgb(154 170 192 / 18%);

  i {
    position: absolute;
    inset: 0 40% 0 0;
    border-radius: 4px;
    background: #00d4ff;
  }
}

.hs-phone-art-shadow {
  position: absolute;
  bottom: -38px;
  left: 50%;
  width: 90%;
  height: 34px;
  border-radius: 50%;
  background: radial-gradient(
    closest-side,
    rgb(0 212 255 / 35%),
    rgb(0 212 255 / 0%)
  );
  filter: blur(6px);
  transform: translateX(-50%);
}

@keyframes hs-phone-bob {
  0%,
  100% {
    transform: rotateY(var(--tilt)) rotateX(6deg) translateY(0);
  }

  50% {
    transform: rotateY(calc(var(--tilt) + 4deg)) rotateX(4deg) translateY(-12px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .hs-phone-art.is-floating .hs-phone-art-body {
    animation: none;
  }
}
</style>
