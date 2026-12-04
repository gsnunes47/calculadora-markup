package main

import (
	"errors"
	"strconv"

	"calculadora/internal/pricing"
)

// App expõe as operações da aplicação aos bindings do Wails.
type App struct{}

// CalculationResult transporta preços em centavos e percentual como strings,
// preservando inteiros maiores que o limite de precisão de Number no JavaScript.
type CalculationResult struct {
	UnitPrice  string `json:"unitPrice"`
	TotalPrice string `json:"totalPrice"`
	Markup     string `json:"markup"`
}

// Calculate recebe custo em centavos e quantidade como inteiros decimais em texto.
// Validações comerciais e cálculos permanecem no domínio.
func (a *App) Calculate(cost, quantity string) (CalculationResult, error) {
	return a.calculate(cost, quantity, nil)
}

// CalculateWithMarkup aplica o percentual manual, sem alterar a tabela de regras.
func (a *App) CalculateWithMarkup(cost, quantity, markup string) (CalculationResult, error) {
	value, err := strconv.ParseInt(markup, 10, 64)
	if err != nil {
		return CalculationResult{}, errors.New("informe um acréscimo inteiro dentro do limite permitido")
	}
	return a.calculate(cost, quantity, &value)
}

func (a *App) calculate(cost, quantity string, markup *int64) (CalculationResult, error) {
	costValue, err := strconv.ParseInt(cost, 10, 64)
	if err != nil {
		return CalculationResult{}, errors.New("informe o custo em centavos inteiros dentro do limite permitido")
	}
	quantityValue, err := strconv.ParseInt(quantity, 10, 64)
	if err != nil {
		return CalculationResult{}, errors.New("informe uma quantidade inteira dentro do limite permitido")
	}

	var result pricing.Result
	if markup == nil {
		result, err = pricing.Calculate(costValue, quantityValue)
	} else {
		result, err = pricing.CalculateWithMarkup(costValue, quantityValue, *markup)
	}
	if err != nil {
		return CalculationResult{}, err
	}
	return CalculationResult{
		UnitPrice:  strconv.FormatInt(result.UnitPrice, 10),
		TotalPrice: strconv.FormatInt(result.TotalPrice, 10),
		Markup:     strconv.FormatInt(result.Markup, 10),
	}, nil
}
