package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/thbraum/echotracer/internal/scanner"
)

func main() {
	// Target settings (use localhost for local tests).
	// Configurações do alvo (use localhost para testes locais).
	target := "scanme.nmap.org"
	startPort := 1
	endPort := 1024

	fmt.Printf("🚀 EchoTrace: %s (%d-%d)...\n", target, startPort, endPort)
	start := time.Now()

	// Waits for all parallel tasks to finish.
	// Espera todas as tarefas paralelas terminarem.
	var wg sync.WaitGroup

	// Controls access to terminal to avoid messy text.
	// Controla acesso ao terminal para evitar texto bagunçado.
	var mutex sync.Mutex

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)

		// Starts a parallel task (thread) for this port.
		// Inicia uma tarefa paralela (thread) para essa porta.
		go func(p int) {
			// Signals that this task is done.
			// Avisa que essa tarefa terminou.
			defer wg.Done()

			if scanner.ScanPort("tcp", target, p) {
				mutex.Lock()
				fmt.Printf("✅ Port %d OPEN\n", p)
				mutex.Unlock()
			}
		}(port)
	}

	wg.Wait()
	fmt.Printf("\n🏁 Done in %s\n", time.Since(start))
}
