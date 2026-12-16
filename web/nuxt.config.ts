// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',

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
    url: process.env.APP_URL || 'https://httpsms.com',
    name: process.env.APP_NAME || 'httpSMS',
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
      appUrl: process.env.APP_URL || 'https://httpsms.com',
      appName: process.env.APP_NAME || 'HTTP SMS',
      appGithubUrl:
        process.env.APP_GITHUB_URL || 'https://github.com/NdoleStudio/httpsms',
      appDocumentationUrl:
        process.env.APP_DOCUMENTATION_URL || 'https://docs.httpsms.com',
      appDownloadUrl:
        process.env.APP_DOWNLOAD_URL || 'https://apk.httpsms.com/HttpSms.apk',
      appEnv: process.env.APP_ENV || 'production',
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
  },

  app: {
    head: {
      titleTemplate: '%s',
      title: 'Convert your android phone into an SMS gateway - httpSMS',
      htmlAttrs: { lang: 'en' },
      script: [
        ...(process.env.BILLING_ENABLED === 'true'
          ? [
              { src: '/integrations.js', async: true, defer: true },
              {
                src: 'https://lmsqueezy.com/affiliate.js',
                async: true,
                defer: true,
              },
            ]
          : []),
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
        { name: 'twitter:site', content: '@NdoleStudio' },
        { name: 'twitter:card', content: 'summary_large_image' },
        {
          property: 'og:title',
          content: 'Convert your android phone into an SMS gateway - httpSMS',
        },
        {
          property: 'og:description',
          content:
            'Use your android phone to send and receive SMS messages using a simple HTTP API.',
        },
        {
          property: 'og:image',
          content: 'https://httpsms.com/header.png',
        },
      ],
      link: [{ rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }],
    },
  },
})
