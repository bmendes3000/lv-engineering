import rss from '@astrojs/rss';
import { getCollection } from 'astro:content';
export async function GET(context) {
  const articles = await getCollection('articlesPt', ({data}) => !data.draft);
  return rss({
    title: 'LV Engineering',
    description: 'Engenharia de software, cloud, infraestrutura, IA e finanças digitais.',
    site: context.site!,
    items: articles.map((article) => ({
      title: article.data.title,
      description: article.data.description,
      pubDate: article.data.pubDate,
      link: `/pt/artigos/${article.id}/`,
    })),
  });
}
