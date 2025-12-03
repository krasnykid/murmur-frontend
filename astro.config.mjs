// @ts-check
import { defineConfig } from "astro/config";

import vue from "@astrojs/vue";

import tailwindcss from "@tailwindcss/vite";

// https://astro.build/config
export default defineConfig({
  output: "static",

  integrations: [vue()],

  vite: {
    plugins: [tailwindcss()],
    server: {
      proxy: {
        "/api/run": "http://localhost:8080",
      },
    },
  },
});
