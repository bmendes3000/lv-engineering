// Mini-verificador de historico no espirito do Jepsen/Knossos:
// clientes concorrentes gravam invoke/complete de cada operacao e um
// verificador decide se existe uma linearizacao valida do historico.
package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Op struct {
	ID       int
	Client   int
	Write    bool
	Value    int
	Invoke   int64
	Complete int64
}

type register interface {
	Write(v int)
	Read() int
}

type correctRegister struct {
	mu    sync.Mutex
	value int
}

func (r *correctRegister) Write(v int) {
	r.mu.Lock()
	r.value = v
	r.mu.Unlock()
}

func (r *correctRegister) Read() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.value
}

// brokenRegister simula uma particao: escritas sao confirmadas na
// primaria, mas as leituras vao para uma replica isolada, congelada
// no estado de antes da particao.
type brokenRegister struct {
	mu      sync.Mutex
	primary int
	replica int
}

func (r *brokenRegister) Write(v int) {
	r.mu.Lock()
	r.primary = v
	r.mu.Unlock()
}

func (r *brokenRegister) Read() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.replica
}

type recorder struct {
	clock atomic.Int64
	mu    sync.Mutex
	ops   []Op
	next  atomic.Int64
}

func (rec *recorder) do(client int, write bool, value int, reg register) {
	op := Op{
		ID:     int(rec.next.Add(1)),
		Client: client,
		Write:  write,
		Invoke: rec.clock.Add(1),
	}
	// Latencia simulada: sem ela as operacoes quase nao se sobrepoem
	// e o historico vira uma fila trivial de verificar.
	time.Sleep(time.Duration(rand.Intn(300)) * time.Microsecond)
	if write {
		reg.Write(value)
		op.Value = value
	} else {
		op.Value = reg.Read()
	}
	op.Complete = rec.clock.Add(1)
	rec.mu.Lock()
	rec.ops = append(rec.ops, op)
	rec.mu.Unlock()
}

func runHistory(seed int64, reg register) []Op {
	const clients, opsPerClient = 4, 6
	rec := &recorder{}
	rec.do(0, true, 1, reg)
	if broken, ok := reg.(*brokenRegister); ok {
		broken.mu.Lock()
		broken.replica = 1
		broken.mu.Unlock()
	}

	var wg sync.WaitGroup
	for c := 1; c <= clients; c++ {
		wg.Add(1)
		go func(client int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(seed*100 + int64(client)))
			for i := 0; i < opsPerClient; i++ {
				if rng.Intn(100) < 60 {
					rec.do(client, true, client*1000+i+2, reg)
				} else {
					rec.do(client, false, 0, reg)
				}
			}
		}(c)
	}
	wg.Wait()
	rec.do(99, false, 0, reg)

	sort.Slice(rec.ops, func(i, j int) bool { return rec.ops[i].Invoke < rec.ops[j].Invoke })
	return rec.ops
}

// checkLinearizable procura uma ordem total das operacoes que
// (a) respeite o tempo real: se A completou antes de B invocar, A vem antes;
// (b) respeite a semantica de registrador: leitura devolve a ultima escrita.
// Busca com backtracking e memoizacao de estados mortos (mascara + valor).
func checkLinearizable(ops []Op) (bool, int) {
	n := len(ops)
	precede := make([]uint32, n)
	for i := range ops {
		for j := range ops {
			if ops[j].Complete < ops[i].Invoke {
				precede[i] |= 1 << j
			}
		}
	}
	dead := map[uint64]bool{}
	nodes := 0
	var search func(done uint32, value int) bool
	search = func(done uint32, value int) bool {
		if done == (1<<n)-1 {
			return true
		}
		key := uint64(done)<<32 | uint64(uint32(value))
		if dead[key] {
			return false
		}
		nodes++
		for i, op := range ops {
			if done&(1<<i) != 0 || precede[i]&^done != 0 {
				continue
			}
			if !op.Write && op.Value != value {
				continue
			}
			next := value
			if op.Write {
				next = op.Value
			}
			if search(done|(1<<i), next) {
				return true
			}
		}
		dead[key] = true
		return false
	}
	return search(0, 0), nodes
}

// findViolator aponta uma leitura impossivel: devolveu um valor que ja
// tinha sido sobrescrito por uma escrita confirmada antes de ela comecar.
func findViolator(ops []Op) (read, overwrittenBy Op, found bool) {
	byValue := map[int]Op{}
	for _, op := range ops {
		if op.Write {
			byValue[op.Value] = op
		}
	}
	for _, op := range ops {
		if op.Write {
			continue
		}
		source, ok := byValue[op.Value]
		if !ok {
			continue
		}
		for _, w := range ops {
			if w.Write && source.Complete < w.Invoke && w.Complete < op.Invoke {
				return op, w, true
			}
		}
	}
	return Op{}, Op{}, false
}

type scenarioResult struct {
	name      string
	histories int
	approved  int
	rejected  int
	ops       int
	nodes     int
	elapsed   time.Duration
	example   string
}

func runScenario(name string, broken bool) scenarioResult {
	const rounds = 50
	res := scenarioResult{name: name, histories: rounds}
	for round := 0; round < rounds; round++ {
		var reg register = &correctRegister{}
		if broken {
			reg = &brokenRegister{}
		}
		ops := runHistory(int64(round+1), reg)
		res.ops += len(ops)
		start := time.Now()
		ok, nodes := checkLinearizable(ops)
		res.elapsed += time.Since(start)
		res.nodes += nodes
		if ok {
			res.approved++
		} else {
			res.rejected++
			if res.example == "" {
				if read, w, found := findViolator(ops); found {
					res.example = fmt.Sprintf(
						"leitura #%d (cliente %d) invocada em t=%d devolveu %d, mas a escrita #%d de %d ja tinha sido confirmada em t=%d",
						read.ID, read.Client, read.Invoke, read.Value, w.ID, w.Value, w.Complete)
				}
			}
		}
	}
	return res
}

func main() {
	fmt.Println("Mini-Jepsen: verificador de linearizabilidade de historicos")
	fmt.Println("4 clientes x 6 operacoes + escrita inicial + leitura final de conferencia")
	fmt.Println()
	for _, broken := range []bool{false, true} {
		name := "correto (mutex)"
		if broken {
			name = "quebrado (particao, replica velha)"
		}
		res := runScenario(name, broken)
		fmt.Printf("Cenario: %s\n", res.name)
		fmt.Printf("  historicos testados : %d\n", res.histories)
		fmt.Printf("  operacoes no total  : %d (%d por historico)\n", res.ops, res.ops/res.histories)
		fmt.Printf("  aprovados           : %d\n", res.approved)
		fmt.Printf("  reprovados          : %d\n", res.rejected)
		fmt.Printf("  nos de busca        : %d (media %.0f por historico)\n",
			res.nodes, float64(res.nodes)/float64(res.histories))
		fmt.Printf("  tempo de verificacao: %s no total, %s em media por historico\n",
			res.elapsed.Round(time.Microsecond),
			(res.elapsed / time.Duration(res.histories)).Round(time.Microsecond))
		if res.example != "" {
			fmt.Printf("  violacao apontada   : %s\n", res.example)
		}
		fmt.Println()
	}
}
