import { defineConfig } from 'astro/config';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://lvengineering.is-a.dev',
  integrations: [
    mdx(),
    sitemap({
      // Redirects legados /pt/* não entram no sitemap.
      filter: (page) => !new URL(page).pathname.startsWith('/pt/'),
    }),
  ],
  trailingSlash: 'always',
  // Português vive na raiz; /pt/* são páginas-stub de redirect
  // em src/pages/pt/ para não quebrar links já compartilhados.
});
