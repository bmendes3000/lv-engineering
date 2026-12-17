import { defineConfig } from 'astro/config';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://lvengineering.is-a.dev',
  integrations: [mdx(), sitemap()],
  trailingSlash: 'always',
  // Português vive na raiz, sem prefixo /pt/; inglês em /en/.
});
