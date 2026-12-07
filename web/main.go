//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"

	"calculadora/internal/pricing"
)

func result(values []js.Value) any {
	if len(values) < 2 || len(values) > 3 {
		return map[string]any{"error": "quantidade de argumentos inválida"}
	}

	cost, err := strconv.ParseInt(values[0].String(), 10, 64)
	if err != nil {
		return map[string]any{"error": "informe o custo em centavos inteiros dentro do limite permitido"}
	}
	quantity, err := strconv.ParseInt(values[1].String(), 10, 64)
	if err != nil {
		return map[string]any{"error": "informe uma quantidade inteira dentro do limite permitido"}
	}

	var calculated pricing.Result
	if len(values) == 3 {
		markup, parseErr := strconv.ParseInt(values[2].String(), 10, 64)
		if parseErr != nil || markup < 0 {
			return map[string]any{"error": "informe um acréscimo inteiro dentro do limite permitido"}
		}
		calculated, err = pricing.CalculateWithMarkup(cost, quantity, markup)
	} else {
		calculated, err = pricing.Calculate(cost, quantity)
	}
	if err != nil {
		return map[string]any{"error": err.Error()}
	}

	return map[string]any{
		"unitPrice":  strconv.FormatInt(calculated.UnitPrice, 10),
		"totalPrice": strconv.FormatInt(calculated.TotalPrice, 10),
		"markup":     strconv.FormatInt(calculated.Markup, 10),
	}
}

func main() {
	calculate := js.FuncOf(func(_ js.Value, values []js.Value) any { return result(values) })
	calculateWithMarkup := js.FuncOf(func(_ js.Value, values []js.Value) any { return result(values) })
	js.Global().Set("calculadoraWasm", map[string]any{
		"calculate":          calculate,
		"calculateWithMarkup": calculateWithMarkup,
	})
	select {}
}
