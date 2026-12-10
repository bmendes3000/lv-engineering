import { defineConfig } from 'astro/config';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://lvengineering.io',
  // Temporário: sem o domínio personalizado ativo, o site é servido em
  // bmendes3000.github.io/lv-engineering/ e os links relativos à raiz
  // quebrariam. Quando o domínio lvengineering.io estiver no ar, remover
  // esta linha para o site voltar a servir na raiz do domínio.
  base: '/lv-engineering',
  integrations: [mdx(), sitemap()],
  output: 'static',
  build: {
    format: 'directory',
  },
});
