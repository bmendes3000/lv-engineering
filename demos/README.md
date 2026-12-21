# Demos em Go dos artigos do blog L&V

Código-fonte dos demos medidos citados nos artigos. Cada pasta é
independente: entre nela e rode `go run .` (no `monorepo/`, veja o
README próprio; no `squad-agentica/`, `go run main.go`).

| Pasta | O que demonstra |
|---|---|
| `go-channels/` | Throughput de canais com buffers 0/1/16/1024, worker pool (fan-out/fan-in) e mutex vs canal |
| `k8s-reconciliacao/` | Loop de reconciliação estilo Kubernetes |
| `kafka-assignors/` | As quatro estratégias de atribuição de partições do Kafka (Range, RoundRobin, Sticky, CooperativeSticky) |
| `monorepo/` | Monorepo Go com `go.work`: 3 serviços compartilhando o pacote `ledger` |
| `raft/` | Simulação em processo de um cluster Raft de 5 nós (eleição, replicação, falha) |
| `squad-agentica/` | Squad agêntica: sequencial vs paralelo vs hierárquico (tempo e tokens) |
| `stablecoins/` | Colateralização, health factor, liquidação e arbitragem de peg (simulação determinística) |

Binários compilados não são versionados (ver `.gitignore` desta pasta).
