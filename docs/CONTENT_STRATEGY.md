# Estratégia editorial

## Cadência inicial sugerida

- 1 artigo aprofundado por semana ou a cada duas semanas.
- 1 Engineering Note curta entre artigos.
- 1 laboratório reproduzível por mês.

## Backlog inicial

### Software Engineering
- Go channels e backpressure em pipelines concorrentes
- Java 21: virtual threads, limites e observabilidade
- Kotlin no backend: decisões e trade-offs
- Rate limiting distribuído em Go

### Kubernetes & Infrastructure
- Kubernetes: entendendo o ecossistema
- Addons essenciais para um cluster de produção
- HPA vs KEDA: quando usar cada um
- Istio: traffic management, segurança e observabilidade
- GitOps com Argo CD

### Cloud Architecture
- DynamoDB: hot partitions e estratégias de mitigação
- SQS: throughput, retries, DLQ e idempotência
- Projetando sistemas resilientes na AWS
- FinOps aplicado a workloads Kubernetes

### AI & LLM
- Laboratório local com Ollama
- RAG: do documento à resposta
- MCP: conectando LLMs a sistemas externos
- Avaliação e observabilidade de aplicações com LLM

### System Design & Architecture
- Rate limiting em sistemas distribuídos
- Backpressure e controle de fluxo
- Idempotência em arquiteturas event-driven
- Canary e blue-green deployment

### Stablecoins & Digital Finance
- Stablecoins: fundamentos e modelos de estabilidade
- Arquitetura de pagamentos com stablecoins
- Custódia e gestão segura de chaves
- Reconciliação entre ledger interno e blockchain
- Integração de stablecoins em aplicações Go
- Monitoramento on-chain e detecção de anomalias
- Smart contracts: ameaças, testes e auditoria
- Compliance, KYC/AML e riscos operacionais

## Critérios de qualidade

- Explicar para quem o artigo é útil.
- Separar fatos, hipóteses e opinião.
- Citar documentação oficial e fontes primárias.
- Incluir data de atualização em assuntos voláteis.
- Apresentar riscos e trade-offs.
- Não transformar conteúdo técnico financeiro em recomendação de investimento.


## Backlog editorial inicial

Os tópicos abaixo são propostas de pauta, não artigos publicados. Quando um texto estiver pronto, crie um arquivo `.mdx` em `src/content/articles/pt/`, preencha o frontmatter e remova `draft: true` (ou mantenha `draft: false`). A home e a página da categoria serão atualizadas automaticamente pelo build.

### Code
- Go: desenho de pipelines concorrentes com channels, workers e backpressure.
- Java 21: virtual threads, structured concurrency e limites de uso.
- Kotlin + Spring Boot: decisões práticas para serviços de alta disponibilidade.
- APIs HTTP e gRPC: benchmark, latência, throughput e tuning.

### Kubernetes
- Kubernetes addons: CNI, CoreDNS, Metrics Server e Gateway API.
- EKS em produção: desenho de clusters, upgrades e operação segura.
- KEDA + SQS: autoscaling orientado a eventos sem tempestade de pods.
- Istio: traffic shifting, canary releases e observabilidade.

### Cloud
- AWS Well-Architected aplicado a workloads de alto volume.
- DynamoDB: hot partitions, capacity modes e controle de throughput.
- FinOps em EKS: requests, limits, Karpenter e rightsizing.
- SQS, SNS e EventBridge: como escolher e combinar.

### AI & LLM
- Ollama local: laboratório de LLM em um Mac com memória limitada.
- RAG em produção: ingestão, chunking, retrieval e avaliação.
- MCP: arquitetura segura para ferramentas e agentes.
- Observabilidade de aplicações com LLM: custo, latência e qualidade.

### Arquitetura
- Sistemas distribuídos: idempotência, retries e circuit breakers.
- Zero downtime: estratégias de migração e compatibilidade.
- Gestão de segredos e rotação de chaves com KMS.
- Event-driven architecture: consistência, ordenação e replay.

### Stablecoins
- Stablecoins: modelos de emissão, reservas e resgate.
- Custódia e gestão de chaves: threat model e controles.
- Integração de stablecoins com sistemas de pagamentos.
- Reconciliação entre ledger interno e transações on-chain.
- Compliance, monitoramento e observabilidade em operações digitais.
