# Publicar um artigo

O blog é estático: não há painel público, cadastro, comentários ou banco de dados. A publicação é feita pelo mantenedor do repositório.

## Criar artigo

1. Crie um arquivo em `src/content/articles/pt/`, por exemplo `minha-pauta.mdx`.
2. Copie o frontmatter abaixo e ajuste os campos.
3. Coloque a capa em `public/images/articles/` (proporção 16:9, SVG ou WebP otimizado).
4. Faça commit e push para a branch principal.
5. O GitHub Actions valida e publica o site no GitHub Pages.

```yaml
---
title: "Título do artigo"
description: "Resumo curto e objetivo."
category: "code"
tags: ["Go", "Backend"]
difficulty: "intermediate"
lang: "pt"
pubDate: 2026-12-10
readingTime: 8
draft: false
cover: "/images/articles/minha-pauta.webp"
---
```

Categorias válidas: `code`, `kubernetes`, `cloud`, `ai`, `architecture`, `stablecoins`.

## Destaque automático na home

A home escolhe o artigo publicado com `pubDate` mais recente. Não é necessário marcar `featured: true`. Artigos com `draft: true` não são publicados e não aparecem na home nem nas categorias.

## GitHub Pages

O projeto gera arquivos estáticos e usa GitHub Actions para deploy. Para um repositório chamado `lv-engineering` no GitHub Pages, configure o `site` e o `base` no `astro.config.mjs` para o endereço real do repositório, ou use um domínio próprio e configure o `CNAME`. O deploy de um domínio `username.github.io` e o deploy de um projeto em `username.github.io/lv-engineering/` têm configurações de caminho diferentes.
