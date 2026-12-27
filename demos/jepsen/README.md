# Demo: mini-Jepsen (verificador de linearizabilidade)

Acompanha o artigo "Jepsen: como provar que seu sistema está errado
(antes do cliente)" do blog L&V.

Clientes concorrentes operam um registrador (write/read) gravando o
histórico de cada operação (invoke/complete com relógio lógico). Um
verificador estilo Knossos simplificado decide, por backtracking com
memoização, se existe uma linearização do histórico que respeite o
tempo real e a semântica de registrador.

Dois cenários, 50 históricos cada (26 operações por histórico:
escrita inicial + 4 clientes × 6 operações + leitura final):

- **correto (mutex)** — esperado: 50 aprovados, 0 reprovados.
- **quebrado (partição, réplica velha)** — escritas confirmadas na
  primária, leituras respondidas por uma réplica isolada e congelada.
  Esperado: 0 aprovados, 50 reprovados, com a leitura violadora
  apontada.

## Como rodar

```bash
go run .
```

Sem dependências além da biblioteca padrão. Tempos e nós de busca
variam um pouco entre execuções (escalonamento das goroutines);
aprovações/reprovações são estáveis.

## Limites

Verificador didático: um único registrador, históricos pequenos
(26 operações). Linearizabilidade é NP-difícil no caso geral; sem a
poda por tempo real e a memoização, a busca explode combinatoriamente.
O Jepsen de verdade usa o Knossos/Elle, modelos mais ricos e
históricos muito maiores, com técnicas de poda bem mais sérias.
