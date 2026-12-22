import process from 'node:process'

import tailwindcss from '@tailwindcss/vite'

import { name, version } from './package.json'

const { SKEW_BASE } = process.env

export default defineNuxtConfig({
  modules: [
    '@nuxt/fonts',
    '@nuxt/scripts',
    '@vueuse/nuxt',
    '@nuxtjs/seo',
    'nuxt-security',
    '@nuxt/icon',
    '@nuxt/a11y',
    '@nuxt/hints',
    'reka-ui/nuxt',
    '@sentry/nuxt/module',
  ],
  $development: {
    routeRules: { '/vpn/__nuxt_hints/**': { security: { xssValidator: false } } },
    security: { headers: { crossOriginEmbedderPolicy: 'unsafe-none' } },
  },
  devtools: { enabled: true },
  app: {
    baseURL: '/vpn/',
    head: { templateParams: { separator: '•' } },
  },
  css: ['~/assets/main.css'],
  site: {
    url: 'https://example.com',
    name: 'VPN CBPF',
    description: 'Tutorial de acesso à VPN do Centro Brasileiro de Pesquisas Físicas',
    indexable: false,
    defaultLocale: 'pt-BR',
  },
  runtimeConfig: {
    public: {
      production: false,
      siteUrl: '',
      name,
      version,
      sentryDsn: '',
    },
  },
  ignore: ['api/**'],
  sourcemap: {
    client: 'hidden',
    server: true,
  },
  devServer: { port: 8000 },
  compatibilityDate: '2026-09-26',
  nitro: { preset: 'bun' },
  vite: {
    plugins: [tailwindcss()],
    server: { allowedHosts: ['.example.com'] },
  },
  fonts: {
    families: [
      { name: 'IBM Plex Sans', weights: [400, 500, 600, 700], global: true },
      { name: 'IBM Plex Mono', weights: [400, 500], global: true },
    ],
  },
  icon: { cssLayer: 'base' },
  linkChecker: { enabled: false },
  robots: { robotsTxt: false },
  scripts: {
    registry: {
      umamiAnalytics: {
        bundle: false,
        proxy: false,
        trigger: 'onNuxtReady',
        hostUrl: 'https://umami.example.com',
        websiteId: '00000000-0000-0000-0000-000000000000',
        beforeSend: 'umamiBeforeSend',
        domains: ['example.com'],
        scriptInput: { src: 'https://umami.example.com/script.js' },
      },
    },
  },
  security: {
    headers: {
      permissionsPolicy: {
        fullscreen: ['self', '"https://www.youtube-nocookie.com"', '"https://player.vimeo.com"'],
      },
      contentSecurityPolicy: {
        'img-src': [
          "'self'",
          'https://assets.example.com',
          'https://assets.example.com',
          'data:',
          'blob:',
        ],
        'script-src': [
          "'self'",
          'https:',
          "'unsafe-inline'",
          "'strict-dynamic'",
          "'nonce-{{nonce}}'",
          "'wasm-unsafe-eval'",
        ],
        'worker-src': ["'self'", 'blob:'],
      },
    },
  },
  sentry: {
    telemetry: false,
    sentryUrl: 'https://bugs.example.com',
    org: 'demo',
    project: 'VPN-NUXT',
    release: { name: `${name}@${version}`, create: false, finalize: false },
  },
  skewProtection: {
    reloadStrategy: 'prompt',
    maxNumberOfVersions: 5,
    retentionDays: 14,
    serviceWorker: false,
    ...(SKEW_BASE && { storage: { driver: 'fs-lite', base: SKEW_BASE } }),
  },
})
