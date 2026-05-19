package scanner

import (
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

type Resultado struct {
	Porta  int
	Banner string
}

func ScanPort(host string, port int) (bool, string) {
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return false, ""
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(1 * time.Second))

	buffer := make([]byte, 1024)

	n, err := conn.Read(buffer)
	if err != nil {
		return true, ""
	}

	banner := strings.TrimSpace(string(buffer[:n]))
	return true, banner
}

func Scan(host string, startPort, endPort int) {
	var wg sync.WaitGroup
	semaforo := make(chan struct{}, 100)

	resultados := make(chan Resultado, endPort-startPort+1)

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)

		go func(p int) {
			defer wg.Done()

			semaforo <- struct{}{}
			defer func() { <-semaforo }()

			aberta, banner := ScanPort(host, p)
			if aberta {
				resultados <- Resultado{Porta: p, Banner: banner}
			}
		}(port)
	}

	wg.Wait()
	close(resultados)

	var portas []Resultado
	for resultado := range resultados {
		portas = append(portas, resultado)
	}

	sort.Slice(portas, func(i, j int) bool {
		return portas[i].Porta < portas[j].Porta
	})

	for _, r := range portas {
		if r.Banner != "" {
			fmt.Printf("porta %d aberta — %s\n", r.Porta, r.Banner)
		} else {
			fmt.Printf("porta %d aberta\n", r.Porta)
		}
	}
	fmt.Println("scan concluído")
}
