import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";
import { VitePWA } from "vite-plugin-pwa";

import { localeSplit } from "./locale-split.ts";

export default defineConfig({
  plugins: [
    localeSplit(),
    react(),
    tailwindcss(),
    VitePWA({
      registerType: "autoUpdate",
      injectRegister: false,
      manifest: false,
      workbox: {
        globPatterns: ["**/*.{js,css,html,svg,woff2}"],
        navigateFallback: "/index.html",
        navigateFallbackDenylist: [/^\/api\//],
        importScripts: ["/push-sw.js"],
        runtimeCaching: [
          {
            urlPattern: ({ url }) => url.pathname.startsWith("/api/v1/settings/public"),
            handler: "StaleWhileRevalidate",
            options: { cacheName: "public-settings" },
          },
          {
            urlPattern: ({ url }) => /^\/api\/v1\/classrooms\/[^/]+\/meetings/.test(url.pathname),
            handler: "NetworkFirst",
            options: { cacheName: "materials", networkTimeoutSeconds: 4, expiration: { maxEntries: 200 } },
          },
        ],
      },
    }),
  ],
  build: {
    target: "es2022",
    cssCodeSplit: true,
  },
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["./src/test-setup.ts"],
  },
});
