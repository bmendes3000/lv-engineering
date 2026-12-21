// Demo do artigo "Go Channels" do blog L&V.
//
// Mede, de verdade:
//  1. Throughput de 1 produtor -> 1 consumidor com buffer 0, 1, 16 e 1024.
//  2. Worker pool (fan-out/fan-in) com 1, 2, 4, 8 e 16 workers.
//  3. Contador compartilhado: mutex vs canal para um único dono.
//  4. Vazamento de goroutine: send bloqueado sem receptor, contado com
//     runtime.NumGoroutine, e o conserto com select + done.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// trabalho simula uma unidade de CPU determinística (xorshift).
// O resultado é devolvido para o compilador não otimizar o laço embora.
func trabalho(seed uint64, iter int) uint64 {
	x := seed | 1
	for i := 0; i < iter; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	return x
}

// 1) Um produtor, um consumidor, N mensagens. Só muda o tamanho do buffer.
func throughput(buffer, n int) time.Duration {
	ch := make(chan int, buffer)
	done := make(chan struct{})
	go func() {
		soma := 0
		for v := range ch {
			soma += v
		}
		_ = soma
		close(done)
	}()
	inicio := time.Now()
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	<-done
	return time.Since(inicio)
}

// 2) Worker pool: fan-out dos jobs para W workers, fan-in dos resultados.
func workerPool(workers, jobs, iter int) (time.Duration, uint64) {
	entrada := make(chan int, 64)
	saida := make(chan uint64, 64)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range entrada {
				saida <- trabalho(uint64(j+1), iter)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(saida) // quem fecha é quem coordena os produtores
	}()
	go func() {
		for j := 0; j < jobs; j++ {
			entrada <- j
		}
		close(entrada) // quem fecha é o produtor
	}()
	inicio := time.Now()
	var total uint64
	for r := range saida {
		total ^= r
	}
	return time.Since(inicio), total
}

// 3a) Contador protegido por mutex.
func contadorMutex(goroutines, porGoroutine int) time.Duration {
	var mu sync.Mutex
	contador := 0
	var wg sync.WaitGroup
	inicio := time.Now()
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < porGoroutine; i++ {
				mu.Lock()
				contador++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	_ = contador
	return time.Since(inicio)
}

// 3b) Contador dono de uma goroutine só; os outros mandam pelo canal.
func contadorCanal(goroutines, porGoroutine int) time.Duration {
	incrementos := make(chan struct{}, 1024)
	done := make(chan int)
	go func() {
		contador := 0
		for range incrementos {
			contador++
		}
		done <- contador
	}()
	var wg sync.WaitGroup
	inicio := time.Now()
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < porGoroutine; i++ {
				incrementos <- struct{}{}
			}
		}()
	}
	wg.Wait()
	close(incrementos)
	_ = <-done
	return time.Since(inicio)
}

// 4) Vazamento: goroutine bloqueada num send que ninguém recebe.
func vazamento() (antes, durante, depois int) {
	runtime.GC()
	time.Sleep(50 * time.Millisecond)
	antes = runtime.NumGoroutine()

	// O bug clássico: resultado num canal sem buffer, mas quem chamou
	// desistiu (timeout) e nunca mais recebe. A goroutine fica para sempre.
	for i := 0; i < 100; i++ {
		resultado := make(chan int) // sem buffer!
		go func() { resultado <- 42 }()
		// ... timeout aqui: ninguém recebe de `resultado`.
	}
	time.Sleep(50 * time.Millisecond)
	durante = runtime.NumGoroutine()

	// O conserto: buffer 1 (o send nunca bloqueia) ou select com done.
	// Aqui, buffer 1: a goroutine deposita e termina, mesmo sem receptor.
	for i := 0; i < 100; i++ {
		resultado := make(chan int, 1)
		go func() { resultado <- 42 }()
	}
	time.Sleep(50 * time.Millisecond)
	depois = runtime.NumGoroutine()
	return antes, durante, depois
}

func main() {
	fmt.Printf("Go %s | NumCPU=%d | GOMAXPROCS=%d\n\n",
		runtime.Version(), runtime.NumCPU(), runtime.GOMAXPROCS(0))

	const n = 2_000_000
	fmt.Printf("== 1 produtor -> 1 consumidor, %d mensagens ==\n", n)
	for _, buffer := range []int{0, 1, 16, 1024} {
		d := throughput(buffer, n)
		fmt.Printf("buffer %4d: %8s  %6.1f ns/msg  %5.1f M msg/s\n",
			buffer, d.Round(time.Millisecond),
			float64(d.Nanoseconds())/n, float64(n)/d.Seconds()/1e6)
	}

	const jobs, iter = 20_000, 20_000
	fmt.Printf("\n== worker pool: %d jobs, %d iteracoes de CPU cada ==\n", jobs, iter)
	var base time.Duration
	for _, w := range []int{1, 2, 4, 8, 16} {
		d, _ := workerPool(w, jobs, iter)
		if w == 1 {
			base = d
		}
		fmt.Printf("workers %2d: %8s  %7.0f jobs/s  speedup %.2fx\n",
			w, d.Round(time.Millisecond), float64(jobs)/d.Seconds(),
			float64(base)/float64(d))
	}

	const g, porG = 8, 250_000
	fmt.Printf("\n== contador: %d goroutines x %d incrementos ==\n", g, porG)
	dm := contadorMutex(g, porG)
	dc := contadorCanal(g, porG)
	fmt.Printf("mutex: %8s  %.1f ns/incremento\n", dm.Round(time.Millisecond), float64(dm.Nanoseconds())/(g*porG))
	fmt.Printf("canal: %8s  %.1f ns/incremento\n", dc.Round(time.Millisecond), float64(dc.Nanoseconds())/(g*porG))

	antes, durante, depois := vazamento()
	fmt.Printf("\n== vazamento de goroutine ==\n")
	fmt.Printf("antes=%d  com 100 sends bloqueados=%d  apos +100 com buffer 1=%d\n",
		antes, durante, depois)
}
