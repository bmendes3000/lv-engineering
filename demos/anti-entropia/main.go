// Demo do artigo "Anti-entropia: como réplicas descobrem que divergiram
// sem varrer tudo" (blog L&V).
//
// Duas réplicas KV com 100.000 chaves. A réplica B ficou fora do ar e
// perdeu um número conhecido de escritas (metade alterada, metade
// ausente). Reconciliamos de dois jeitos e contamos o que cruzaria a rede:
//
//  1. varredura completa: A manda o hash de todas as chaves, B compara;
//  2. Merkle tree: as chaves são agrupadas em buckets de 64 por faixa do
//     espaço de chaves; só descemos nos galhos cujo hash diverge e só
//     trocamos hashes por chave dentro dos buckets divergentes.
//
// Nos dois casos, depois de localizar a divergência, A transfere os
// registros divergentes para B (A é a fonte da verdade nesta demo; num
// sistema real a resolução usa versão/vector clock e tombstones).
//
// Rode com: go run .
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"time"
)

const (
	totalKeys  = 100_000
	bucketSize = 64
	valueSize  = 128
	hashSize   = sha256.Size
)

type record struct {
	value   string
	version uint64
}

type replica map[string]record

func keyAt(i int) string { return fmt.Sprintf("user:%06d", i) }

func valueAt(i int, version uint64) string {
	b := make([]byte, valueSize)
	for j := range b {
		b[j] = byte('a' + (i+int(version)+j)%26)
	}
	return string(b)
}

// buildPair cria A completa e B divergente: das `divergent` chaves
// espalhadas uniformemente, metade ficou com versão antiga em B e
// metade nem existe em B.
func buildPair(divergent int) (a, b replica) {
	a = make(replica, totalKeys)
	b = make(replica, totalKeys)
	step := totalKeys / divergent
	for i := 0; i < totalKeys; i++ {
		k := keyAt(i)
		a[k] = record{value: valueAt(i, 2), version: 2}
		b[k] = record{value: valueAt(i, 2), version: 2}
	}
	for n := 0; n < divergent; n++ {
		i := n * step
		k := keyAt(i)
		if n%2 == 0 {
			b[k] = record{value: valueAt(i, 1), version: 1}
		} else {
			delete(b, k)
		}
	}
	return a, b
}

func recordHash(key string, rec record) [hashSize]byte {
	h := sha256.New()
	h.Write([]byte(key))
	var v [8]byte
	binary.BigEndian.PutUint64(v[:], rec.version)
	h.Write(v[:])
	h.Write([]byte(rec.value))
	var out [hashSize]byte
	copy(out[:], h.Sum(nil))
	return out
}

func entryBytes(key string, rec record) int {
	return len(key) + len(rec.value) + 8
}

type result struct {
	hashesExchanged int
	recordsMoved    int
	bytesOnWire     int
	elapsed         time.Duration
}

// fullScan: A envia o hash de cada chave; B compara com o seu e pede
// os registros que divergem.
func fullScan(a, b replica) result {
	start := time.Now()
	res := result{hashesExchanged: totalKeys}
	for i := 0; i < totalKeys; i++ {
		k := keyAt(i)
		sent := recordHash(k, a[k])
		local, ok := b[k]
		if !ok || recordHash(k, local) != sent {
			res.recordsMoved++
			res.bytesOnWire += entryBytes(k, a[k])
			b[k] = a[k]
		}
	}
	res.bytesOnWire += res.hashesExchanged * hashSize
	res.elapsed = time.Since(start)
	return res
}

// merkleTree guarda os níveis de baixo para cima; levels[0] são as
// folhas (um hash por bucket), o último nível tem só a raiz.
type merkleTree struct {
	levels [][][hashSize]byte
}

func buildTree(r replica) merkleTree {
	buckets := (totalKeys + bucketSize - 1) / bucketSize
	leaves := make([][hashSize]byte, buckets)
	for bucket := 0; bucket < buckets; bucket++ {
		h := sha256.New()
		for i := bucket * bucketSize; i < min((bucket+1)*bucketSize, totalKeys); i++ {
			k := keyAt(i)
			if rec, ok := r[k]; ok {
				rh := recordHash(k, rec)
				h.Write(rh[:])
			}
		}
		copy(leaves[bucket][:], h.Sum(nil))
	}
	levels := [][][hashSize]byte{leaves}
	for len(levels[len(levels)-1]) > 1 {
		prev := levels[len(levels)-1]
		next := make([][hashSize]byte, (len(prev)+1)/2)
		for i := range next {
			h := sha256.New()
			h.Write(prev[2*i][:])
			if 2*i+1 < len(prev) {
				h.Write(prev[2*i+1][:])
			} else {
				h.Write(prev[2*i][:])
			}
			copy(next[i][:], h.Sum(nil))
		}
		levels = append(levels, next)
	}
	return merkleTree{levels: levels}
}

func (t merkleTree) root() [hashSize]byte {
	top := t.levels[len(t.levels)-1]
	return top[0]
}

// divergentBuckets desce as duas árvores em paralelo: galho com hash
// igual é podado; galho divergente pede os hashes dos filhos. Conta
// quantos hashes cruzariam a rede (raiz + filhos de nós divergentes).
func divergentBuckets(a, b merkleTree) (buckets []int, hashesExchanged int) {
	type node struct{ level, index int }
	hashesExchanged = 1 // a raiz
	if a.root() == b.root() {
		return nil, hashesExchanged
	}
	stack := []node{{level: len(a.levels) - 1, index: 0}}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n.level == 0 {
			buckets = append(buckets, n.index)
			continue
		}
		for _, child := range [2]int{2 * n.index, 2*n.index + 1} {
			if child >= len(a.levels[n.level-1]) {
				continue
			}
			hashesExchanged++
			if a.levels[n.level-1][child] != b.levels[n.level-1][child] {
				stack = append(stack, node{level: n.level - 1, index: child})
			}
		}
	}
	sort.Ints(buckets)
	return buckets, hashesExchanged
}

// merkleRepair constrói as árvores (custo local, medido à parte),
// localiza os buckets divergentes e, só dentro deles, troca hashes
// por chave para achar os registros a transferir.
func merkleRepair(a, b replica) (res result, treeBuild time.Duration) {
	start := time.Now()
	treeA := buildTree(a)
	treeB := buildTree(b)
	treeBuild = time.Since(start)

	start = time.Now()
	buckets, treeHashes := divergentBuckets(treeA, treeB)
	res.hashesExchanged = treeHashes
	for _, bucket := range buckets {
		for i := bucket * bucketSize; i < min((bucket+1)*bucketSize, totalKeys); i++ {
			k := keyAt(i)
			res.hashesExchanged++ // hash da chave, só no bucket divergente
			local, ok := b[k]
			if !ok || recordHash(k, local) != recordHash(k, a[k]) {
				res.recordsMoved++
				res.bytesOnWire += entryBytes(k, a[k])
				b[k] = a[k]
			}
		}
	}
	res.bytesOnWire += res.hashesExchanged * hashSize
	res.elapsed = time.Since(start)
	return res, treeBuild
}

func assertConverged(a, b replica, scenario string) {
	if buildTree(a).root() != buildTree(b).root() {
		panic("réplicas não convergiram: " + scenario)
	}
}

func main() {
	fmt.Printf("réplicas com %d chaves, valor de %d bytes, bucket de %d chaves, hash SHA-256 de %d bytes\n\n",
		totalKeys, valueSize, bucketSize, hashSize)
	fmt.Println("| divergência | método | hashes trocados | registros transferidos | bytes na rede | tempo |")
	fmt.Println("|---|---|---|---|---|---|")
	for _, divergent := range []int{10, 100, 1000} {
		a1, b1 := buildPair(divergent)
		scan := fullScan(a1, b1)
		assertConverged(a1, b1, "varredura")

		a2, b2 := buildPair(divergent)
		merkle, treeBuild := merkleRepair(a2, b2)
		assertConverged(a2, b2, "merkle")

		fmt.Printf("| %d | varredura completa | %d | %d | %d | %s |\n",
			divergent, scan.hashesExchanged, scan.recordsMoved, scan.bytesOnWire, scan.elapsed.Round(time.Microsecond))
		fmt.Printf("| %d | Merkle tree | %d | %d | %d | %s (+%s p/ construir as 2 árvores) |\n",
			divergent, merkle.hashesExchanged, merkle.recordsMoved, merkle.bytesOnWire,
			merkle.elapsed.Round(time.Microsecond), treeBuild.Round(time.Microsecond))
		fmt.Printf("  -> Merkle trocou %.1fx menos hashes e %.1fx menos bytes que a varredura\n",
			float64(scan.hashesExchanged)/float64(merkle.hashesExchanged),
			float64(scan.bytesOnWire)/float64(merkle.bytesOnWire))
	}
}
