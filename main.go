package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Address struct {
	CEP         string
	Logradouro  string
	Bairro      string
	Cidade      string
	UF          string
	Complemento string
}

type result struct {
	API     string
	Address Address
	Err     error
}

type brasilAPIResponse struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

type viaCEPResponse struct {
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	UF          string `json:"uf"`
	Erro        bool   `json:"erro"`
}

func main() {
	cep := "01153000"
	if len(os.Args) > 1 {
		cep = os.Args[1]
	}

	cep = onlyDigits(cep)
	if len(cep) != 8 {
		fmt.Println("Uso: go run . <cep>")
		fmt.Println("Ex.: go run . 01153000")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	ch := make(chan result, 2)

	go fetchBrasilAPI(ctx, cep, ch)
	go fetchViaCEP(ctx, cep, ch)

	var errs []string
	for i := 0; i < 2; i++ {
		select {
		case r := <-ch:
			if r.Err == nil {
				cancel() // cancela a requisição mais lenta
				printResult(r)
				return
			}
			errs = append(errs, fmt.Sprintf("%s: %v", r.API, r.Err))
		case <-ctx.Done():
			fmt.Println("Erro: timeout (1s)")
			return
		}
	}

	fmt.Println("Nenhuma API retornou sucesso.")
	for _, e := range errs {
		fmt.Println("-", e)
	}
}

func fetchBrasilAPI(ctx context.Context, cep string, ch chan<- result) {
	url := "https://brasilapi.com.br/api/cep/v1/" + cep

	var resp brasilAPIResponse
	err := getJSON(ctx, url, &resp)
	if err != nil {
		ch <- result{API: "BrasilAPI", Err: err}
		return
	}

	ch <- result{
		API: "BrasilAPI",
		Address: Address{
			CEP:        resp.CEP,
			Logradouro: resp.Street,
			Bairro:     resp.Neighborhood,
			Cidade:     resp.City,
			UF:         resp.State,
		},
	}
}

func fetchViaCEP(ctx context.Context, cep string, ch chan<- result) {
	url := "http://viacep.com.br/ws/" + cep + "/json/"

	var resp viaCEPResponse
	err := getJSON(ctx, url, &resp)
	if err != nil {
		ch <- result{API: "ViaCEP", Err: err}
		return
	}

	if resp.Erro {
		ch <- result{API: "ViaCEP", Err: fmt.Errorf("CEP não encontrado")}
		return
	}

	ch <- result{
		API: "ViaCEP",
		Address: Address{
			CEP:         resp.CEP,
			Logradouro:  resp.Logradouro,
			Bairro:      resp.Bairro,
			Cidade:      resp.Localidade,
			UF:          resp.UF,
			Complemento: resp.Complemento,
		},
	}
}

func getJSON(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return json.NewDecoder(resp.Body).Decode(out)
}

func printResult(r result) {
	fmt.Println("API vencedora:", r.API)
	fmt.Println("CEP:", r.Address.CEP)
	fmt.Println("Logradouro:", r.Address.Logradouro)
	fmt.Println("Bairro:", r.Address.Bairro)
	fmt.Println("Cidade/UF:", r.Address.Cidade+" - "+r.Address.UF)
	if strings.TrimSpace(r.Address.Complemento) != "" {
		fmt.Println("Complemento:", r.Address.Complemento)
	}
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
		}
	}
	return b.String()
}
