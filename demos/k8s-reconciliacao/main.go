package main

import (
	"fmt"
	"math/rand"
)

// Reconciler é um control loop de brinquedo, no espírito do Kubernetes:
// ele NÃO executa comandos ("crie 3 pods"); ele compara o estado
// desejado com o estado real e age para fechar a diferença.
// Se algo falhar no caminho, o próximo ciclo simplesmente tenta de novo.
type Reconciler struct {
	Desired int // spec.replicas
	Actual  int // pods vivos agora
	// Limite de ações por ciclo, como o rate limiting de um controller real.
	MaxPerCycle int
}

func (r *Reconciler) Reconcile() (actions int) {
	diff := r.Desired - r.Actual
	if diff > r.MaxPerCycle {
		diff = r.MaxPerCycle
	}
	if diff < -r.MaxPerCycle {
		diff = -r.MaxPerCycle
	}
	r.Actual += diff
	if diff < 0 {
		return -diff
	}
	return diff
}

func main() {
	rng := rand.New(rand.NewSource(42))

	// Cenário 1: escalar de 0 para 100 réplicas, no máximo 10 por ciclo.
	r := &Reconciler{Desired: 100, Actual: 0, MaxPerCycle: 10}
	cycles, total := 0, 0
	for r.Actual != r.Desired {
		total += r.Reconcile()
		cycles++
	}
	fmt.Printf("escala 0->100: %d ciclos, %d ações\n", cycles, total)

	// Cenário 2: já convergido, mas a cada ciclo o "mundo real" mata
	// pods aleatoriamente (nó cai, OOM, deploy ruim...). O controller
	// só observa a diferença e repõe. Rodamos 1000 ciclos.
	r = &Reconciler{Desired: 100, Actual: 100, MaxPerCycle: 10}
	total, minActual, below := 0, 100, 0
	for i := 0; i < 1000; i++ {
		killed := rng.Intn(6) // 0..5 pods morrem por ciclo
		if killed > r.Actual {
			killed = r.Actual
		}
		r.Actual -= killed
		if r.Actual < minActual {
			minActual = r.Actual
		}
		if r.Actual < r.Desired {
			below++
		}
		total += r.Reconcile() // repõe tudo: diff <= 5 < limite de 10
	}
	fmt.Printf("1000 ciclos com falhas: %d reposições, mínimo observado %d/%d, ciclos abaixo do desejado antes do reconcile: %d, estado final %d/%d\n",
		total, minActual, r.Desired, below, r.Actual, r.Desired)

	// Cenário 3: desastre — metade do cluster some de uma vez.
	r = &Reconciler{Desired: 100, Actual: 50, MaxPerCycle: 10}
	cycles = 0
	for r.Actual != r.Desired {
		r.Reconcile()
		cycles++
	}
	fmt.Printf("desastre 50->100: reconvergiu em %d ciclos\n", cycles)

	// Cenário 4: idempotência — reconciliar já convergido não faz nada.
	r = &Reconciler{Desired: 100, Actual: 100, MaxPerCycle: 10}
	fmt.Printf("já convergido: %d ações (idempotente)\n", r.Reconcile())
}
