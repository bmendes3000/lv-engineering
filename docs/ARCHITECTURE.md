# Arquitetura do site

## Princípios

1. Static-first: páginas geradas no build, sem backend no MVP.
2. Content-first: artigos em Markdown/MDX e schema validado.
3. Componentes pequenos e reutilizáveis.
4. Taxonomia centralizada em `src/data/categories.ts`.
5. Tipos compartilhados em `src/types/`.
6. Idiomas separados por diretório para facilitar revisão editorial.
7. Build reproduzível e deploy automatizado.

## Onde colocar cada coisa?

- Componentes visuais reutilizáveis: `src/components/`.
- Composição de páginas: `src/layouts/`.
- Conteúdo editorial: `src/content/articles/{pt,en}/`.
- Metadados e categorias: `src/data/`.
- Rotas: `src/pages/`.
- Tokens, tema e responsividade: `src/styles/`.
- Assets públicos: `public/`.
- Documentação de decisões: `docs/`.

## Evolução sem complexidade prematura

Não adicionar banco de dados, CMS ou API enquanto Markdown/MDX atender. Se o volume editorial crescer, avaliar CMS headless sem alterar os contratos de conteúdo. Manter projetos hands-on de maior porte em repositórios próprios e referenciá-los nos artigos.
