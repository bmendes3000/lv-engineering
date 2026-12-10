import { defineCollection, z } from 'astro:content';
import { glob } from 'astro/loaders';

const articleSchema = z.object({
  title: z.string(),
  description: z.string(),
  category: z.enum([
    'code',
    'kubernetes',
    'cloud',
    'ai',
    'architecture',
    'stablecoins',
  ]),
  tags: z.array(z.string()).default([]),
  difficulty: z.enum(['beginner', 'intermediate', 'advanced']).default('intermediate'),
  lang: z.enum(['pt', 'en']),
  pubDate: z.coerce.date(),
  updatedDate: z.coerce.date().optional(),
  readingTime: z.number().positive().optional(),
  featured: z.boolean().default(false),
  draft: z.boolean().default(false),
  translationKey: z.string().optional(),
  cover: z.string().optional(),
});

const articlesPt = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/articles/pt' }),
  schema: articleSchema,
});

const articlesEn = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/articles/en' }),
  schema: articleSchema,
});

export const collections = { articlesPt, articlesEn };
