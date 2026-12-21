// Demo: squad agêntica — sequencial vs paralelo vs hierárquico.
//
// Simula 12 subtarefas de pesquisa (latências determinísticas de 80–320 ms,
// como chamadas a um modelo/ferramenta) executadas de três formas:
//
//  1. Agente único sequencial: um contexto só, que acumula o resultado
//     bruto de cada subtarefa. A cada passo, o modelo relê tudo o que já
//     viu — o custo em tokens de entrada cresce de forma quadrática.
//  2. Squad paralela: orquestrador despacha 4 subagentes workers com
//     contexto isolado. Cada worker vê só a sua subtarefa e devolve um
//     resumo curto; o orquestrador só lê resumos.
//  3. Hierárquica: orquestrador -> 3 líderes -> workers. Mais um nível de
//     resumo (contexto do topo ainda menor), ao custo de uma rodada extra
//     de coordenação (latência de handoff).
//
// Custo simulado em tokens de entrada (o que o modelo lê a cada chamada):
//   - system prompt + instruções: 2.000 tokens por agente
//   - resultado bruto de uma subtarefa: 3.000 tokens
//   - resumo devolvido por um subagente: 300 tokens
package main

import (
	"fmt"
	"sync"
	"time"
)

const (
	systemPrompt = 2000 // tokens por agente
	bruto        = 3000 // tokens do resultado bruto de uma subtarefa
	resumo       = 300  // tokens do resumo que o subagente devolve
	handoff      = 25 * time.Millisecond
)

// latências determinísticas das 12 subtarefas (ms)
var latencias = []int{320, 140, 260, 90, 210, 300, 120, 180, 240, 100, 280, 160}

type resultado struct {
	estrategia string
	tempo      time.Duration
	tokensIn   int
	chamadas   int
}

func trabalhar(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// 1. Agente único: contexto acumula tudo; a chamada i relê system +
// resultados brutos das i-1 subtarefas anteriores + a atual.
func sequencial() resultado {
	inicio := time.Now()
	tokens, chamadas := 0, 0
	for i, ms := range latencias {
		tokens += systemPrompt + i*bruto + bruto
		chamadas++
		trabalhar(ms)
	}
	// síntese final relê o contexto inteiro
	tokens += systemPrompt + len(latencias)*bruto
	chamadas++
	return resultado{"1 agente sequencial", time.Since(inicio), tokens, chamadas}
}

// worker isolado: contexto próprio, devolve só o resumo.
func worker(ms int) int {
	trabalhar(ms)
	return systemPrompt + bruto // lê system + sua subtarefa
}

// 2. Squad paralela: N workers com fila compartilhada; orquestrador lê
// apenas os resumos na síntese.
func paralela(n int) resultado {
	inicio := time.Now()
	fila := make(chan int, len(latencias))
	for _, ms := range latencias {
		fila <- ms
	}
	close(fila)

	var mu sync.Mutex
	tokens, chamadas := 0, 0
	var wg sync.WaitGroup
	for w := 0; w < n; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ms := range fila {
				custo := worker(ms)
				mu.Lock()
				tokens += custo
				chamadas++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	// síntese do orquestrador: system + 12 resumos
	tokens += systemPrompt + len(latencias)*resumo
	chamadas++
	return resultado{fmt.Sprintf("squad paralela (%d workers)", n), time.Since(inicio), tokens, chamadas}
}

// 3. Hierárquica: 3 líderes, cada um coordena 4 subtarefas em paralelo e
// devolve 1 resumo consolidado; o topo lê só 3 resumos. Cada handoff
// (despacho e retorno) custa latência de coordenação.
func hierarquica() resultado {
	inicio := time.Now()
	const lideres = 3
	porLider := len(latencias) / lideres

	var mu sync.Mutex
	tokens, chamadas := 0, 0
	var wg sync.WaitGroup
	for l := 0; l < lideres; l++ {
		wg.Add(1)
		go func(l int) {
			defer wg.Done()
			time.Sleep(handoff) // despacho orquestrador -> líder
			var wg2 sync.WaitGroup
			for _, ms := range latencias[l*porLider : (l+1)*porLider] {
				wg2.Add(1)
				go func(ms int) {
					defer wg2.Done()
					time.Sleep(handoff) // despacho líder -> worker
					custo := worker(ms)
					mu.Lock()
					tokens += custo
					chamadas++
					mu.Unlock()
				}(ms)
			}
			wg2.Wait()
			// líder consolida: lê system + 4 resumos dos workers
			mu.Lock()
			tokens += systemPrompt + porLider*resumo
			chamadas++
			mu.Unlock()
			time.Sleep(handoff) // retorno líder -> orquestrador
		}(l)
	}
	wg.Wait()
	// topo: system + 3 resumos consolidados
	tokens += systemPrompt + lideres*resumo
	chamadas++
	return resultado{"hierárquica (3 líderes)", time.Since(inicio), tokens, chamadas}
}

func main() {
	fmt.Printf("%d subtarefas, latências de %d–%d ms\n\n", len(latencias), 90, 320)
	base := sequencial()
	for _, r := range []resultado{base, paralela(2), paralela(4), paralela(12), hierarquica()} {
		fmt.Printf("%-26s tempo %6.2fs  speedup %4.1fx  tokens-in %7d  chamadas %d\n",
			r.estrategia, r.tempo.Seconds(), float64(base.tempo)/float64(r.tempo), r.tokensIn, r.chamadas)
	}
}
