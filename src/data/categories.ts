import type { Category } from '../types/site';
const base = (import.meta.env.BASE_URL.endsWith('/') ? import.meta.env.BASE_URL : import.meta.env.BASE_URL + '/');

export const categories: Category[] = [
  { id: 'code', label: 'Code', description: 'Go · Java · Kotlin · Python', href: `${base}engenharia/code/`, accent: 'purple' },
  { id: 'kubernetes', label: 'Kubernetes', description: 'EKS · Istio · KEDA · ArgoCD', href: `${base}engenharia/kubernetes/`, accent: 'blue' },
  { id: 'cloud', label: 'Cloud', description: 'AWS · GCP · FinOps · Serverless', href: `${base}engenharia/cloud/`, accent: 'green' },
  { id: 'ai', label: 'IA & LLM', description: 'Ollama · RAG · MCP · Agentes', href: `${base}engenharia/ai/`, accent: 'pink' },
  { id: 'architecture', label: 'Arquitetura', description: 'System Design · Resiliência · Escala', href: `${base}engenharia/architecture/`, accent: 'orange' },
  { id: 'stablecoins', label: 'Stablecoins', description: 'Blockchain · Pagamentos · Tokenização', href: `${base}engenharia/stablecoins/`, accent: 'teal' },
];

export const categoryLabel = (id: string) =>
  categories.find((category) => category.id === id)?.label ?? id;
