# Demo: anti-entropia com Merkle tree

Companheira do artigo "Anti-entropia: como réplicas descobrem que divergiram
sem varrer tudo" do blog L&V.

Duas réplicas KV com 100.000 chaves (valor de 128 bytes). A réplica B perdeu
um número conhecido de escritas — metade das chaves divergentes ficou com
versão antiga, metade sumiu. O programa reconcilia de dois jeitos e conta o
que cruzaria a rede em cada um:

1. **Varredura completa** — A envia o hash SHA-256 de todas as 100.000
   chaves; B compara e pede os registros divergentes.
2. **Merkle tree** — chaves agrupadas em buckets de 64 por faixa do espaço
   de chaves (1.563 folhas); só descemos nos galhos cujo hash diverge e só
   trocamos hashes por chave dentro dos buckets divergentes.

Cenários: 10, 100 e 1.000 chaves divergentes, espalhadas uniformemente
(pior caso para a árvore: cada divergência cai num bucket diferente).
Depois do reparo, o programa confere que as raízes das duas árvores
coincidem; se não coincidirem, ele quebra com `panic`.

## Como rodar

```bash
go run .
```

Sem dependências além da biblioteca padrão. Saída de referência (contagens
são determinísticas; tempos variam por máquina):

```
| divergência | método | hashes trocados | registros transferidos | bytes na rede | tempo |
|---|---|---|---|---|---|
| 10 | varredura completa | 100000 | 10 | 3201470 | ~150-180ms |
| 10 | Merkle tree | 805 | 10 | 27230 | ~1ms (+~160-220ms p/ construir as 2 árvores) |
| 100 | varredura completa | 100000 | 100 | 3214700 | ~145-185ms |
| 100 | Merkle tree | 7393 | 100 | 251276 | ~10-14ms (+~190-315ms p/ construir as 2 árvores) |
| 1000 | varredura completa | 100000 | 1000 | 3347000 | ~140-165ms |
| 1000 | Merkle tree | 67130 | 1000 | 2295160 | ~95-118ms (+~160-235ms p/ construir as 2 árvores) |
```

## Simplificações honestas

- Tudo roda em processo: "bytes na rede" é contabilidade (hashes × 32 bytes
  + registros transferidos), não tráfego real. Latência e round-trips da
  descida na árvore não aparecem — num sistema real, cada nível é uma
  ida e volta (ou você manda subárvores inteiras e troca round-trip por bytes).
- A é a fonte da verdade. Num sistema real, quem vence é decidido por
  versão/vector clock, e deleção precisa de tombstone — sem ele, a
  anti-entropia "ressuscita" dado apagado.
- A árvore é reconstruída do zero a cada reparo, e isso custa mais CPU
  local do que a varredura. Sistemas reais mantêm a árvore incrementalmente
  ou a constroem durante a compactação; a economia da Merkle tree é de
  rede e de leitura de disco no caminho de comparação, não de CPU gratuita.
