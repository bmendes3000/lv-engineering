# LV Engineering

**Engineering Beyond Boundaries.**  
Uma publicação independente sobre software engineering, infraestrutura, cloud, IA, arquitetura e finanças digitais — inspirada por Laura & Valentina.

## Stack

- Astro + TypeScript
- Markdown / MDX para conteúdo
- Shiki (syntax highlighting nativo do Astro)
- Mermaid (adicionar diagramas quando necessário)
- Pagefind para indexação de busca estática
- GitHub Actions + GitHub Pages
- Domínio personalizado: `lvengineering.io`

O projeto começa sem backend e sem banco de dados. O conteúdo fica versionado no Git.

## Começar localmente

Requisitos: Node.js 22 LTS e npm.

```bash
npm install
npm run dev
```

O primeiro `npm install` gera `package-lock.json`; mantenha esse arquivo versionado. Depois de gerar e commitar o lockfile, troque `npm install` por `npm ci` nos workflows para builds totalmente reproduzíveis.

Verificações e build:

```bash
npm run check
npm run build
npm run preview
```

## Estrutura

```text
src/
  components/       # componentes reutilizáveis
  content/
    articles/
      pt/           # artigos em português
      en/           # artigos em inglês
  data/             # navegação, categorias e taxonomias
  layouts/          # layouts de página
  pages/            # rotas do site
  styles/           # tokens e estilos globais
  types/            # tipos compartilhados
public/             # assets estáticos, favicon e CNAME
.github/workflows/  # CI e deploy
```

### Convenção de conteúdo

- Um arquivo por artigo.
- Slugs curtos, em kebab-case.
- Frontmatter obrigatório validado em `src/content.config.ts`.
- `translationKey` relaciona traduções.
- `draft: true` mantém um artigo fora do build público.
- `category` deve usar um dos IDs definidos no schema.

Exemplo:

```yaml
---
title: "Título do artigo"
description: "Resumo objetivo e útil para mecanismos de busca."
category: "stablecoins"
tags: ["Blockchain", "Payments"]
difficulty: "intermediate"
lang: "pt"
pubDate: 2026-12-09
readingTime: 8
featured: false
draft: true
translationKey: "stablecoin-architecture"
---
```

## Categorias editoriais

| ID | Área | Escopo |
|---|---|---|
| `code` | Software Engineering | Go, Java, Kotlin, Python, padrões e performance |
| `kubernetes` | Kubernetes | EKS, addons, CNI, Istio, KEDA, GitOps |
| `cloud` | Cloud Architecture | AWS, GCP, serverless, FinOps e observabilidade |
| `ai` | AI & LLM | Ollama, RAG, MCP, agentes e avaliação |
| `architecture` | Arquitetura | sistemas distribuídos, resiliência, segurança e design |
| `stablecoins` | Stablecoins & Digital Finance | blockchain, pagamentos, smart contracts, custódia, compliance e reconciliação |

### Diretriz para Stablecoins

Tratar a área como engenharia e infraestrutura financeira, não como promoção de ativos. Separar explicações técnicas de opiniões; apresentar riscos de emissor, reservas, liquidez, custódia, smart contracts e regulação; citar fontes primárias e datar informações que mudam. Não publicar recomendações de compra/venda.

## Padrão editorial

Artigos devem preferir esta estrutura:

1. Problema e contexto
2. Conceitos essenciais
3. Arquitetura ou desenho
4. Implementação / laboratório reproduzível
5. Testes e observabilidade
6. Trade-offs, segurança e custos
7. Conclusão e referências

Sempre que possível, incluir código executável, versões utilizadas, pré-requisitos, comandos de limpeza e links para repositórios de laboratório.

## Fluxo de contribuição

1. Criar branch `content/<slug>` ou `feature/<escopo>`.
2. Adicionar ou editar o artigo em `src/content/articles/pt/` e, quando houver tradução, em `en/`.
3. Executar `npm run check` e `npm run build`.
4. Abrir Pull Request.
5. Aguardar CI e revisão.
6. Fazer merge em `main`; o workflow publica no GitHub Pages.

## Publicação no GitHub Pages

1. Criar um repositório chamado `lv-engineering`.
2. Enviar o conteúdo deste projeto para a branch `main`.
3. Em **Settings → Pages**, selecionar **GitHub Actions** como source.
4. Configurar o domínio `lvengineering.io` em **Settings → Pages**.
5. Criar os registros DNS indicados pelo GitHub no provedor do domínio.
6. Manter o arquivo `public/CNAME` com `lvengineering.io`.
7. Aguardar a emissão do certificado HTTPS.

O workflow `deploy.yml` publica o conteúdo de `dist/` automaticamente após cada push em `main`.

## Roadmap

- [ ] Refinar logo, ilustrações originais e mascote LV Tech Dog.
- [ ] Completar homepage e páginas de categorias.
- [ ] Adicionar páginas individuais para todas as categorias.
- [ ] Implementar busca Pagefind (indexação já prevista no build).
- [ ] Adicionar diagramas Mermaid e botão de copiar código.
- [ ] Completar alternância PT/EN com links entre traduções.
- [ ] Adicionar Open Graph, JSON-LD e metadados sociais.
- [ ] Criar laboratórios com repositórios separados quando fizer sentido.
- [ ] Adicionar testes de acessibilidade e Lighthouse no CI.

## Licença e identidade

O código pode ser distribuído sob MIT após decisão do mantenedor. A marca, os textos e as ilustrações originais da LV Engineering devem ter política de uso própria. Não utilizar personagens, logos ou assets de franquias protegidas.


## Publicação e manutenção

- A home destaca automaticamente o artigo publicado mais recente (data `pubDate`).
- Cada categoria possui uma página própria e lista somente os artigos publicados daquela área.
- Capas são arquivos locais em `public/images/articles/`, preferencialmente SVG ou WebP em 16:9.
- O backlog de pautas está em `docs/CONTENT_STRATEGY.md`.
- O passo a passo para publicar está em `docs/PUBLISHING.md`.
- Não há comentários, contas de leitores, formulários ou painel público de publicação: o conteúdo é mantido diretamente no GitHub pelo autor.


## Visual identity — official direction

The visual system follows the LV Engineering editorial homepage: lavender/purple palette, custom LV mark, illustrated hero with Laura, Valentina and LV Tech Dog, six engineering domains, latest-article spotlight, featured list and image-led article cards. The hero illustration is a local SVG (`public/images/lv-hero.svg`) and article covers are local assets under `public/images/articles/`.

## GitHub Pages setup

1. Create a public repository named `lv-engineering` under your GitHub account.
2. The site is already configured for `https://bmendes3000.github.io/lv-engineering` (`site` + `base: '/lv-engineering'` in `astro.config.mjs`). When the custom domain `lvengineering.io` goes live, change `site` to `https://lvengineering.io` and remove the `base` line.
3. Push this project to the `main` branch.
4. In repository Settings → Pages, select **GitHub Actions** as the build and deployment source.
5. The workflow publishes on every push to `main`.

The repository is public for reading, but only the repository owner and collaborators you explicitly authorize can write. There is no public article submission, comments, login or reader account system.

## Add a new article

Create a `.mdx` file in `src/content/articles/pt/`, add frontmatter with `title`, `description`, `category`, `pubDate`, `readingTime`, `draft: false` and `cover`. The homepage sorts published articles by `pubDate`; the newest becomes the main spotlight automatically.
