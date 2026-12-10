const base = import.meta.env.BASE_URL;
import type { Category } from '../types/site';

export const categories: Category[] = [
  { id: 'code', label: 'Code', description: 'Go, Java, Kotlin, Python, concorrência e boas práticas.', href: `${base}pt/engenharia/code/`, accent: 'purple' },
  { id: 'kubernetes', label: 'Kubernetes', description: 'Containers, EKS, KEDA, Istio, addons e platform engineering.', href: `${base}pt/engenharia/kubernetes/`, accent: 'blue' },
  { id: 'cloud', label: 'Cloud', description: 'AWS, GCP, arquitetura cloud, custos e FinOps.', href: `${base}pt/engenharia/cloud/`, accent: 'green' },
  { id: 'ai', label: 'AI & LLM', description: 'Modelos, agentes, RAG, MCP e aplicações com IA.', href: `${base}pt/engenharia/ai/`, accent: 'pink' },
  { id: 'architecture', label: 'Arquitetura', description: 'Sistemas distribuídos, segurança, escala e resiliência.', href: `${base}pt/engenharia/architecture/`, accent: 'orange' },
  { id: 'stablecoins', label: 'Stablecoins', description: 'Blockchain, pagamentos, smart contracts e infraestrutura financeira.', href: `${base}pt/engenharia/stablecoins/`, accent: 'teal' },
];

export const categoryLabel = (id: string) =>
  categories.find((category) => category.id === id)?.label ?? id;
