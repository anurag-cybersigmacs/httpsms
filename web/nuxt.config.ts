import { fileURLToPath } from 'node:url'

// https://nuxt.com/docs/api/configuration/nuxt-config
// Public URL and name of this deployment.
const siteUrl = (process.env.APP_URL || 'https://sms.cybersigmacs.com').replace(
  /\/+$/,
  '',
)
const siteName = process.env.APP_NAME || 'SigmaMsg'

export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',

  hooks: {
    // Nuxt leaves *.d.ts and *.d.mts files out of the public folder, but the
    // TypeScript types of the Node SDK in public/sdks are a download.
    'nitro:init'(nitro) {
      nitro.options.ignore.push(
        `!${fileURLToPath(new URL('./public/sdks/**', import.meta.url))}`,
      )
    },
  },

  ssr: false,

  modules: [
    '@nuxt/eslint',
    'vuetify-nuxt-module',
    '@pinia/nuxt',
    '@nuxtjs/google-fonts',
    '@nuxtjs/seo',
  ],

  googleFonts: {
    families: {
      Roboto: [100, 300, 400, 500, 700, 900],
      // Public website typography (see app/assets/styles/site.scss).
      'Space Grotesk': [400, 500, 600, 700],
      Inter: [400, 500, 600, 700],
      'JetBrains Mono': [400, 500],
    },
    display: 'swap',
    download: true,
  },

  css: [
    'vuetify/styles',
    'v-phone-input/styles',
    // Scoped under .hs-site, so it only affects the public website layout.
    '~/assets/styles/site.scss',
  ],

  site: {
    url: siteUrl,
    name: siteName,
    description:
      'Turn your Android phone into an SMS gateway. Send and receive text messages worldwide with a simple HTTP API — no SMS provider or short code required.',
    defaultLocale: 'en',
  },

  // Authenticated app routes that should never appear in search engines or the
  // sitemap. The marketing/blog/legal pages remain public and indexable.
  robots: {
    disallow: [
      '/messages',
      '/threads',
      '/settings',
      '/billing',
      '/bulk-messages',
      '/heartbeats',
      '/phone-api-keys',
      '/search-messages',
      '/projects',
      '/message-templates',
      '/reports',
    ],
  },

  sitemap: {
    exclude: [
      '/messages',
      '/threads',
      '/threads/**',
      '/settings',
      '/billing',
      '/bulk-messages',
      '/heartbeats/**',
      '/phone-api-keys',
      '/search-messages',
      '/projects',
      '/message-templates',
      '/reports',
      '/login',
    ],
  },

  // The app ships as a client-rendered SPA (ssr: false) served statically, so
  // runtime Satori OG-image generation is not available. Curated static OG
  // images are set per page instead.
  ogImage: {
    enabled: false,
  },

  // Static download assets in /public are valid at runtime but are not Nuxt
  // routes, so exclude them from link validation to avoid false positives.
  linkChecker: {
    excludeLinks: ['/templates/**'],
  },

  build: {
    transpile: ['vuetify', 'chart.js', 'vue-chartjs', 'v-phone-input'],
  },

  vite: {
    define: {
      'process.env.DEBUG': false,
    },
    optimizeDeps: {
      include: [
        '@mdi/js',
        'chartjs-adapter-moment',
        'date-fns',
        'firebase/app',
        'firebase/auth',
        'highlight.js/lib/core',
        'libphonenumber-js',
        'pusher-js',
        'qrcode',
      ],
    },
  },

  vuetify: {
    moduleOptions: {
      prefixComposables: true,
    },
    vuetifyOptions: {
      theme: {
        defaultTheme: 'dark',
      },
      icons: {
        defaultSet: 'mdi-svg',
      },
    },
  },

  runtimeConfig: {
    public: {
      apiBaseUrl: process.env.API_BASE_URL || 'http://localhost:8000',
      clientVersion: process.env.GITHUB_RUN_ID || 'dev',
      appUrl: siteUrl,
      appName: siteName,
      // Where visitors can get the source code (required by the AGPL-3.0).
      appGithubUrl:
        process.env.APP_GITHUB_URL ||
        'https://github.com/anurag-cybersigmacs/httpsms',
      appDownloadUrl:
        process.env.APP_DOWNLOAD_URL || `${siteUrl}/downloads/SigmaMsg.apk`,
      appEnv: process.env.APP_ENV || 'production',
      // Client ID of your own Discord bot. The Discord integration is hidden
      // when this is empty.
      discordClientId: process.env.DISCORD_CLIENT_ID || '',
      // Show pricing, billing and upgrade prompts. Off by default for self-hosted
      // deployments, matching ENTITLEMENT_ENABLED=false (no limits) on the API.
      billingEnabled: process.env.BILLING_ENABLED === 'true',
      checkoutUrl: process.env.CHECKOUT_URL || '',
      enterpriseCheckoutUrl: process.env.ENTERPRISE_CHECKOUT_URL || '',
      cloudflareTurnstileSiteKey:
        process.env.CLOUDFLARE_TURNSTILE_SITE_KEY || '',
      pusherKey: process.env.PUSHER_KEY || '',
      pusherCluster: process.env.PUSHER_CLUSTER || '',
      firebaseApiKey: process.env.FIREBASE_API_KEY || '',
      firebaseAuthDomain: process.env.FIREBASE_AUTH_DOMAIN || '',
      firebaseProjectId: process.env.FIREBASE_PROJECT_ID || '',
      firebaseMessagingSenderId: process.env.FIREBASE_MESSAGING_SENDER_ID || '',
      firebaseAppId: process.env.FIREBASE_APP_ID || '',
      firebaseMeasurementId: process.env.FIREBASE_MEASUREMENT_ID || '',
    },
  },

  nitro: {
    prerender: {
      routes: [],
      failOnError: false,
    },
  },

  routeRules: {
    '/messages': { robots: false },
    '/threads': { robots: false },
    '/threads/**': { robots: false },
    '/settings': { robots: false },
    '/billing': { robots: false },
    '/bulk-messages': { robots: false },
    '/heartbeats/**': { robots: false },
    '/phone-api-keys': { robots: false },
    '/search-messages': { robots: false },
    '/projects': { robots: false },
    '/message-templates': { robots: false },
    '/reports': { robots: false },
  },

  app: {
    head: {
      titleTemplate: '%s',
      title: `${siteName}: turn your Android phone into an SMS gateway`,
      htmlAttrs: { lang: 'en' },
      script: [
        // Captcha for message search, only when a Turnstile site key is configured.
        ...(process.env.CLOUDFLARE_TURNSTILE_SITE_KEY
          ? [
              {
                src: 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit',
              },
            ]
          : []),
      ],
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        {
          name: 'description',
          content:
            'Use your android phone to send and receive SMS messages using a simple HTTP API.',
        },
        { name: 'format-detection', content: 'telephone=no' },
        { name: 'twitter:card', content: 'summary_large_image' },
        {
          property: 'og:title',
          content: `${siteName}: turn your Android phone into an SMS gateway`,
        },
        {
          property: 'og:description',
          content:
            'Use your android phone to send and receive SMS messages using a simple HTTP API.',
        },
        {
          property: 'og:image',
          content: `${siteUrl}/header.png`,
        },
      ],
      link: [{ rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }],
    },
  },
})
