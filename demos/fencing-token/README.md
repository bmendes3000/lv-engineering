# Demo: fencing token

Reproduz a falha clássica do lock distribuído com lease: o dono 1
pausa (GC longo, VM suspensa) por mais tempo que o TTL, o lease
expira, o dono 2 adquire e escreve, e o dono 1 acorda escrevendo
por cima. Sem fencing, a escrita velha vence; com um token
monotônico validado no recurso, ela é rejeitada.

## Como rodar

```bash
go vet ./...
go run .
```

Sem dependências externas. A execução leva ~9 segundos: o Monte
Carlo roda 1.000 rodadas por modo com sleeps reais.

## O que ela mede

1. **Cenário determinístico** — TTL de 50 ms, pausa de 150 ms do
   dono 1. Sem fencing o valor final é a escrita velha; com
   fencing, a escrita velha é rejeitada e o valor novo permanece.
2. **Monte Carlo** — 1.000 rodadas, TTL de 2 ms, pausa aleatória
   do dono 1 entre 0 e 6 ms (seed fixa 42, mesmas pausas nos dois
   modos), dono 2 adquirindo aos 3 ms. Conta corrupções (valor
   final = escrita velha) sem fencing e rejeições com fencing.
3. **Latência da escrita** — 2.000.000 de escritas no recurso,
   com e sem a validação do token, em ns/op.

## Resultados medidos (27/12/2026)

Máquina: VM Linux x86_64, 4 vCPUs, Go 1.25.5. Três execuções:

| Execução | Corrupções sem fencing (/1000) | Corrupções com fencing (/1000) | Escritas velhas rejeitadas | Escrita sem fencing (ns/op) | Escrita com fencing (ns/op) |
| --- | --- | --- | --- | --- | --- |
| 1 | 585 | 0 | 586 | 27,3 | 27,5 |
| 2 | 584 | 0 | 582 | 28,5 | 27,9 |
| 3 | 579 | 0 | 582 | 29,9 | 37,6 |

Notas honestas: das 1.000 pausas sorteadas, 473 são nominalmente
maiores que 3 ms; o número de corrupções é maior porque
`time.Sleep` e o escalonamento de goroutines atrasam o despertar
do dono 1 para além da fronteira em rodadas adicionais — que é,
aliás, exatamente o fenômeno que o artigo discute. A diferença de
latência entre validar ou não o token ficou dentro do ruído
(~27–38 ns/op nos dois modos, dominado pelo mutex).
