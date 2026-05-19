package main

import (
	"flag"
	"fmt"
	"github.com/adolp26/port-scanner/internal/scanner"
)

func main() {
	host := flag.String("host", "localhost", "Host para escanear")
	start := flag.Int("start", 1, "Porta inicial")
	end := flag.Int("end", 1024, "Porta final")
	flag.Parse()

	fmt.Printf("escaneando %s portas %d-%d\n", *host, *start, *end)

	scanner.Scan(*host, *start, *end)
}
