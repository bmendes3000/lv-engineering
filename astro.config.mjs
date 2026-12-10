import { defineConfig } from 'astro/config';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://bmendes3000.github.io',
  // O site é servido em bmendes3000.github.io/lv-engineering/ até o
  // domínio lvengineering.io entrar no ar. Quando o domínio estiver ativo,
  // trocar site para https://lvengineering.io e remover esta linha.
  base: '/lv-engineering',
  integrations: [mdx(), sitemap()],
  trailingSlash: 'always',
});
