<script setup lang="ts">
import { mdiFormatQuoteOpen, mdiOpenInNew } from '@mdi/js'

// Reviews published on G2 and Uneed, quoted exactly as they appear there.
const reviews = [
  {
    name: 'Joysankar M.',
    initials: 'JM',
    rating: 4.5,
    source: 'G2',
    url: 'https://www.g2.com/products/httpsms/reviews/httpsms-review-8589834',
    quote:
      'httpSMS is free platform which transforms your phone into an sms server! It has no hard limit also. It is an innovative idea, I have not seen such tech before. If you have an sms active pack in your phone then good to go with httpSMS.',
  },
  {
    name: 'Edmund Ciego',
    initials: 'EC',
    rating: 5,
    source: 'Uneed',
    url: 'https://www.uneed.best/tool/httpsmscom?tab=comments',
    quote:
      "Outstanding product. Literally have been using this for years since we don't have an sms gateways that can handle http requests costing less than 50 cent per sms in my Country. Love the product and the support! Great work Arnold!",
  },
]

function starFill(rating: number, index: number) {
  const value = rating - index
  if (value >= 1) return 'full'
  if (value >= 0.5) return 'half'
  return 'empty'
}
</script>

<template>
  <section class="hs-section hs-reviews" aria-labelledby="reviews-title">
    <div class="hs-container">
      <LandingSectionHeading
        align="center"
        eyebrow="From the community"
        heading-id="reviews-title"
        tone="violet"
      >
        What people say about
        <span class="hs-gradient-text">httpSMS.</span>
      </LandingSectionHeading>

      <div class="hs-reviews-grid">
        <figure
          v-for="(review, index) in reviews"
          :key="review.name"
          v-reveal="index * 120"
          class="hs-review"
          :class="{ 'is-offset': index === 1 }"
        >
          <LandingIcon class="hs-review-mark" :path="mdiFormatQuoteOpen" />
          <div
            class="hs-review-stars"
            role="img"
            :aria-label="`Rated ${review.rating} out of 5`"
          >
            <svg
              v-for="star in 5"
              :key="star"
              viewBox="0 0 24 24"
              aria-hidden="true"
              :class="`is-${starFill(review.rating, star - 1)}`"
            >
              <defs>
                <linearGradient :id="`half-${index}-${star}`">
                  <stop offset="50%" stop-color="#ffb547" />
                  <stop offset="50%" stop-color="rgb(154 170 192 / 25%)" />
                </linearGradient>
              </defs>
              <path
                :fill="
                  starFill(review.rating, star - 1) === 'half'
                    ? `url(#half-${index}-${star})`
                    : undefined
                "
                d="M12,17.27L18.18,21L16.54,13.97L22,9.24L14.81,8.62L12,2L9.19,8.62L2,9.24L7.45,13.97L5.82,21L12,17.27Z"
              />
            </svg>
            <span class="hs-mono">{{ review.rating }} / 5</span>
          </div>
          <blockquote :cite="review.url">
            <p>“{{ review.quote }}”</p>
          </blockquote>
          <figcaption>
            <span class="hs-review-avatar" aria-hidden="true">{{
              review.initials
            }}</span>
            <span class="hs-review-name">
              <strong>{{ review.name }}</strong>
              <small>Review on {{ review.source }}</small>
            </span>
            <a
              :href="review.url"
              class="hs-review-source"
              target="_blank"
              rel="noopener"
              :aria-label="`Read ${review.name}'s review on ${review.source}`"
            >
              <img
                v-if="review.source === 'Uneed'"
                src="/img/logos/uneed.svg"
                alt=""
                width="58"
                height="16"
              />
              <span v-else class="hs-review-g2">G2</span>
              <LandingIcon :path="mdiOpenInNew" />
            </a>
          </figcaption>
        </figure>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.hs-reviews-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
  max-width: 1080px;
  margin: clamp(44px, 5vw, 72px) auto 0;
}

.hs-review {
  position: relative;
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: clamp(24px, 3vw, 40px);
  overflow: hidden;
  border: 1px solid var(--hs-line);
  border-radius: var(--hs-radius-xl);
  background:
    radial-gradient(circle at 100% 0%, rgb(137 91 255 / 14%), transparent 50%),
    linear-gradient(180deg, #111d33, #0b1426);

  &.is-offset {
    margin-top: 48px;
    background:
      radial-gradient(circle at 100% 0%, rgb(0 212 255 / 12%), transparent 50%),
      linear-gradient(180deg, #111d33, #0b1426);
  }

  blockquote {
    flex: 1;
    margin: 20px 0 0;
  }

  blockquote p {
    margin: 0;
    color: #dbe4f3;
    font-size: clamp(1.02rem, 0.95rem + 0.3vw, 1.18rem);
    line-height: 1.7;
  }

  figcaption {
    display: flex;
    gap: 14px;
    align-items: center;
    margin-top: 28px;
    padding-top: 22px;
    border-top: 1px solid var(--hs-line);
  }
}

.hs-review-mark {
  position: absolute;
  top: 18px;
  right: 22px;
  width: 72px;
  height: 72px;
  color: rgb(255 255 255 / 5%);
}

.hs-review-stars {
  display: flex;
  gap: 3px;
  align-items: center;

  svg {
    width: 20px;
    height: 20px;
  }

  .is-full path {
    fill: var(--hs-amber);
  }

  .is-empty path {
    fill: rgb(154 170 192 / 25%);
  }

  span {
    margin-left: 8px;
    color: var(--hs-muted);
    font-size: 12px;
  }
}

.hs-review-avatar {
  display: grid;
  flex: none;
  place-items: center;
  width: 46px;
  height: 46px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--hs-blue), var(--hs-violet));
  color: #fff;
  font-weight: 700;
  font-size: 14px;
}

.hs-review-name {
  display: flex;
  flex: 1;
  flex-direction: column;

  small {
    color: var(--hs-muted);
    font-size: 12.5px;
  }
}

.hs-review-source {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 8px 12px;
  border: 1px solid var(--hs-line-strong);
  border-radius: 12px;
  color: var(--hs-muted);
  text-decoration: none;
  transition: border-color 0.25s ease;

  svg {
    width: 14px;
    height: 14px;
  }

  &:hover {
    border-color: rgb(0 212 255 / 45%);
    color: var(--hs-text);
  }
}

.hs-review-g2 {
  color: #ff492c;
  font-weight: 800;
  font-size: 15px;
}

@media (width <= 840px) {
  .hs-reviews-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .hs-review.is-offset {
    margin-top: 0;
  }
}
</style>
