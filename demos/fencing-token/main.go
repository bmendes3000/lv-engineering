// Demo: fencing token vs lock distribuído com lease.
//
// Cenário: o dono 1 adquire o lock, pausa (GC longo, VM suspensa,
// stop-the-world) por mais tempo que o TTL, o lease expira, o dono 2
// adquire e escreve. O dono 1 acorda achando que ainda é dono e
// escreve por cima. Sem fencing, a escrita velha vence. Com fencing
// token monotônico validado no recurso, ela é rejeitada.
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// LockService simula um serviço de lock com lease (ex.: Redis com
// TTL, etcd lease, ZooKeeper ephemeral). Cada aquisição bem-sucedida
// recebe um token estritamente crescente: 1, 2, 3, ...
type LockService struct {
	mu        sync.Mutex
	owner     string
	expiresAt time.Time
	nextToken uint64
}

// Acquire tenta pegar o lock por ttl. Só tem sucesso se estiver livre
// ou se o lease anterior já expirou.
func (l *LockService) Acquire(owner string, ttl time.Duration) (uint64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner != "" && time.Now().Before(l.expiresAt) {
		return 0, false
	}
	l.owner = owner
	l.expiresAt = time.Now().Add(ttl)
	l.nextToken++
	return l.nextToken, true
}

// Resource é o recurso protegido (um registro, um arquivo, uma linha
// no banco). Com fencing ligado, ele lembra o maior token já visto
// e rejeita qualquer escrita com token menor.
type Resource struct {
	mu           sync.Mutex
	value        string
	highestToken uint64
	fencing      bool
}

// Write grava value se o token não for velho. Retorna false quando
// a escrita é rejeitada pelo fencing.
func (r *Resource) Write(token uint64, value string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fencing && token < r.highestToken {
		return false
	}
	if token > r.highestToken {
		r.highestToken = token
	}
	r.value = value
	return true
}

func (r *Resource) Value() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.value
}

// scenario roda a falha clássica uma vez, de forma determinística:
// TTL de 50ms, pausa de 150ms do dono 1.
func scenario(fencing bool) (final string, staleAccepted bool) {
	lock := &LockService{}
	res := &Resource{fencing: fencing}

	token1, _ := lock.Acquire("dono-1", 50*time.Millisecond)

	done := make(chan bool, 1)
	go func() {
		// Pausa longa: GC, VM suspensa, rede travada. O processo
		// não sabe que o tempo passou.
		time.Sleep(150 * time.Millisecond)
		done <- res.Write(token1, "escrita-velha-do-dono-1")
	}()

	// O lease expira; o dono 2 adquire legitimamente e escreve.
	time.Sleep(80 * time.Millisecond)
	token2, ok := lock.Acquire("dono-2", 50*time.Millisecond)
	if !ok {
		panic("dono-2 deveria ter adquirido após a expiração")
	}
	res.Write(token2, "escrita-nova-do-dono-2")

	staleAccepted = <-done
	return res.Value(), staleAccepted
}

// monteCarlo roda n rodadas com pausas aleatórias do dono 1 entre
// 0 e 6ms, TTL de 2ms. O dono 2 tenta adquirir aos 3ms. Se a pausa
// passa do TTL e o dono 2 escreve antes, a escrita velha chega
// depois: sem fencing ela corrompe; com fencing ela é rejeitada.
// As mesmas pausas (seed fixa) são reusadas nos dois modos.
func monteCarlo(fencing bool, pauses []time.Duration) (corruptions, rejections int) {
	for _, pause := range pauses {
		lock := &LockService{}
		res := &Resource{fencing: fencing}
		token1, _ := lock.Acquire("dono-1", 2*time.Millisecond)

		done := make(chan bool, 1)
		go func() {
			time.Sleep(pause)
			done <- res.Write(token1, "velho")
		}()

		time.Sleep(3 * time.Millisecond)
		if token2, ok := lock.Acquire("dono-2", 2*time.Millisecond); ok {
			res.Write(token2, "novo")
		}
		accepted := <-done
		// O dono 2 sempre adquire aos 3ms (TTL de 2ms) e escreve
		// "novo". Se o valor final é "velho", a escrita velha
		// chegou depois e sobrescreveu a nova: corrupção.
		if res.Value() == "velho" {
			corruptions++
		}
		if !accepted {
			rejections++
		}
	}
	return corruptions, rejections
}

// writeLatency mede o custo de uma escrita no recurso, com e sem a
// validação do token, em ns/op.
func writeLatency(fencing bool, iterations int) float64 {
	res := &Resource{fencing: fencing}
	start := time.Now()
	for i := 0; i < iterations; i++ {
		res.Write(uint64(i+1), "valor")
	}
	return float64(time.Since(start).Nanoseconds()) / float64(iterations)
}

func main() {
	fmt.Println("== Cenário determinístico (TTL 50ms, pausa 150ms) ==")
	final, accepted := scenario(false)
	fmt.Printf("sem fencing: escrita velha aceita=%v valor final=%q\n", accepted, final)
	final, accepted = scenario(true)
	fmt.Printf("com fencing: escrita velha aceita=%v valor final=%q\n", accepted, final)

	const rounds = 1000
	rng := rand.New(rand.NewSource(42))
	pauses := make([]time.Duration, rounds)
	for i := range pauses {
		pauses[i] = time.Duration(rng.Intn(6000)) * time.Microsecond // 0–6ms
	}

	fmt.Printf("\n== Monte Carlo: %d rodadas, TTL 2ms, pausa aleatória 0–6ms (seed 42) ==\n", rounds)
	corruptions, _ := monteCarlo(false, pauses)
	fmt.Printf("sem fencing: %d/%d rodadas terminaram com a escrita velha por cima (corrupção)\n", corruptions, rounds)
	corruptions, rejections := monteCarlo(true, pauses)
	fmt.Printf("com fencing: %d/%d corrupções, %d escritas velhas rejeitadas\n", corruptions, rounds, rejections)

	const iterations = 2_000_000
	fmt.Printf("\n== Latência da escrita no recurso (%d iterações) ==\n", iterations)
	fmt.Printf("sem fencing: %.1f ns/op\n", writeLatency(false, iterations))
	fmt.Printf("com fencing: %.1f ns/op\n", writeLatency(true, iterations))
}
