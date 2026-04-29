package main

import (
	"fmt"
	"log"

	"github.com/venidobler/agro-hub-api/internal/scraper"
)

func main() {
	fmt.Println("Consultando mercado agrícola de Toledo...")

	cotacao, err := scraper.BuscarCotacaoAtual()
	if err != nil {
		log.Fatalf("Falha fatal ao buscar cotações: %v", err)
	}

	fmt.Println("--------------------------------------------------")
	fmt.Printf("Boletim de: %s (Período da %s)\n", cotacao.Data, cotacao.Periodo)
	fmt.Println("--------------------------------------------------")
	fmt.Printf("🌽 Milho: %s\n", cotacao.Milho)
	fmt.Printf("🌱 Soja : %s\n", cotacao.Soja)
	fmt.Printf("🌾 Trigo: %s\n", cotacao.Trigo)
	fmt.Println("--------------------------------------------------")
}