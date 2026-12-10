# Contributing to LV Engineering

Obrigado por contribuir.

## Branches

- `feature/<short-name>`: código ou funcionalidades.
- `content/<article-slug>`: conteúdo editorial.
- `fix/<short-name>`: correções.

## Artigos

- Escreva em português em `src/content/articles/pt/`.
- Adicione versão em inglês em `src/content/articles/en/` quando estiver revisada.
- Use frontmatter validado pelo schema.
- Prefira exemplos reproduzíveis e indique versões.
- Não publique segredos, tokens, dados pessoais ou conteúdo protegido por direitos autorais.

## Pull requests

Antes de abrir um PR:

```bash
npm run check
npm run build
```

Descreva objetivo, mudanças, como testar e eventuais limitações.
