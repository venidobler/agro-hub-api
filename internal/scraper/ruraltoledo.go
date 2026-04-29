package scraper

import (
	"errors"
	"log"
	"strings"

	"github.com/gocolly/colly/v2"
)

// CotacaoAtual representa os dados do dia
type CotacaoAtual struct {
	Data    string `json:"data"`
	Periodo string `json:"periodo"`
	Milho   string `json:"milho"`
	Soja    string `json:"soja"`
	Trigo   string `json:"trigo"`
}

// BuscarCotacaoAtual extrai os dados mapeando os índices conhecidos do Elementor
func BuscarCotacaoAtual() (*CotacaoAtual, error) {
	var dados []string

	c := colly.NewCollector(
		colly.AllowedDomains("ruraltoledo.com.br", "www.ruraltoledo.com.br"),
	)

	c.OnHTML(".jet-listing-dynamic-field__content", func(e *colly.HTMLElement) {
		texto := strings.TrimSpace(e.Text)
		if texto != "" {
			dados = append(dados, texto)
		}
	})

	c.OnError(func(_ *colly.Response, err error) {
		log.Println("Erro no scraper da Rural Toledo:", err)
	})

	err := c.Visit("https://ruraltoledo.com.br/cotacoes/")
	if err != nil {
		return nil, err
	}

	// Trava de segurança: garante que o layout não mudou e temos os 16 itens
	if len(dados) < 16 {
		return nil, errors.New("layout do site mudou ou dados insuficientes foram carregados")
	}

	// Limpando os prefixos da string
	dataLimpa := strings.Replace(dados[14], "DIA:", "", 1)
	periodoLimpo := strings.Replace(dados[15], "PERÍODO:", "", 1)

	// Montando a nossa struct com os índices exatos
	cotacao := &CotacaoAtual{
		Milho:   dados[0],
		Soja:    dados[1],
		Trigo:   dados[2],
		Data:    strings.TrimSpace(dataLimpa),
		Periodo: strings.TrimSpace(periodoLimpo),
	}

	return cotacao, nil
}