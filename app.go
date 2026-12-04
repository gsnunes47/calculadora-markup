package main

import (
	"errors"
	"strconv"

	"calculadora/internal/pricing"
)

// App expõe as operações da aplicação aos bindings do Wails.
type App struct{}

// CalculationResult transporta preços em centavos como strings para preservar
// inteiros maiores que o limite de precisão de Number no JavaScript.
type CalculationResult struct {
	UnitPrice  string `json:"unitPrice"`
	TotalPrice string `json:"totalPrice"`
	Markup     int64  `json:"markup"`
}

// Calculate recebe custo em centavos e quantidade como inteiros decimais em texto.
// Validações comerciais e cálculos permanecem no domínio.
func (a *App) Calculate(cost, quantity string) (CalculationResult, error) {
	costValue, err := strconv.ParseInt(cost, 10, 64)
	if err != nil {
		return CalculationResult{}, errors.New("informe o custo em centavos inteiros dentro do limite permitido")
	}
	quantityValue, err := strconv.ParseInt(quantity, 10, 64)
	if err != nil {
		return CalculationResult{}, errors.New("informe uma quantidade inteira dentro do limite permitido")
	}

	result, err := pricing.Calculate(costValue, quantityValue)
	if err != nil {
		return CalculationResult{}, err
	}
	return CalculationResult{
		UnitPrice:  strconv.FormatInt(result.UnitPrice, 10),
		TotalPrice: strconv.FormatInt(result.TotalPrice, 10),
		Markup:     result.Markup,
	}, nil
}
