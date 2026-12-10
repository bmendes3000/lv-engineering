import type { Category } from '../types/site';

export const categories: Category[] = [
  { id: 'code', label: 'Code', description: 'Go, Java, Kotlin, Python, concorrência e boas práticas.', href: '/pt/engenharia/code/', accent: 'purple' },
  { id: 'kubernetes', label: 'Kubernetes', description: 'Containers, EKS, KEDA, Istio, addons e platform engineering.', href: '/pt/engenharia/kubernetes/', accent: 'blue' },
  { id: 'cloud', label: 'Cloud', description: 'AWS, GCP, arquitetura cloud, custos e FinOps.', href: '/pt/engenharia/cloud/', accent: 'green' },
  { id: 'ai', label: 'AI & LLM', description: 'Modelos, agentes, RAG, MCP e aplicações com IA.', href: '/pt/engenharia/ai/', accent: 'pink' },
  { id: 'architecture', label: 'Arquitetura', description: 'Sistemas distribuídos, segurança, escala e resiliência.', href: '/pt/engenharia/architecture/', accent: 'orange' },
  { id: 'stablecoins', label: 'Stablecoins', description: 'Blockchain, pagamentos, smart contracts e infraestrutura financeira.', href: '/pt/engenharia/stablecoins/', accent: 'teal' },
];

export const categoryLabel = (id: string) =>
  categories.find((category) => category.id === id)?.label ?? id;
