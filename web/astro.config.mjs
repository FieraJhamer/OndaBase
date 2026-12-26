// @ts-check
import { defineConfig } from 'astro/config';

// https://astro.build/config
export default defineConfig({
  // Set BASE_PATH when the site is served from a subpath, e.g. GitHub Pages.
  base: process.env.BASE_PATH || '/',
});
