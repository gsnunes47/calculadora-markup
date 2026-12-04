// Package pricing contém as regras de precificação comercial.
package pricing

import "errors"

// costBracket representa uma faixa de custo com limite inferior inclusivo,
// em centavos. Os percentuais seguem a ordem de quantityThresholds.
type costBracket struct {
	minCost int64
	markups [6]int64
}

// REVER ISSO
// Quantidades abaixo de 50 também usam a primeira coluna.
var quantityThresholds = [...]int64{1, 50, 100, 300, 500, 1000}

// As faixas estão em ordem crescente. Cada uma termina imediatamente antes
// do início da seguinte; a última não tem limite superior.
var costBrackets = [...]costBracket{
	{minCost: 1, markups: [6]int64{0, 0, 0, 0, 0, 0}},
	{minCost: 200, markups: [6]int64{0, 0, 150, 150, 120, 100}},
	{minCost: 500, markups: [6]int64{0, 150, 100, 90, 80, 75}},
	{minCost: 1000, markups: [6]int64{0, 100, 100, 90, 80, 75}},
	{minCost: 1500, markups: [6]int64{0, 100, 90, 85, 75, 70}},
	{minCost: 2000, markups: [6]int64{0, 100, 90, 80, 70, 65}},
	{minCost: 3000, markups: [6]int64{0, 100, 80, 80, 70, 65}},
	{minCost: 4000, markups: [6]int64{0, 100, 75, 75, 70, 65}},
	{minCost: 5000, markups: [6]int64{0, 100, 75, 70, 65, 60}},
	{minCost: 7000, markups: [6]int64{0, 90, 70, 65, 60, 50}},
}

// Markup retorna o percentual inteiro de acréscimo para um custo unitário em
// centavos e uma quantidade inteira. Ambos devem ser positivos.
// Quantidades intermediárias usam a coluna imediatamente inferior; abaixo
// de 50 usa-se a primeira coluna e a partir de 1000 usa-se a última.
func Markup(cost, quantity int64) (int64, error) {
	if cost <= 0 {
		return 0, errors.New("o custo unitário deve ser positivo")
	}
	if quantity <= 0 {
		return 0, errors.New("a quantidade deve ser positiva")
	}

	column := 0
	for i := len(quantityThresholds) - 1; i > 0; i-- {
		if quantity >= quantityThresholds[i] {
			column = i
			break
		}
	}

	for i := len(costBrackets) - 1; i > 0; i-- {
		if cost >= costBrackets[i].minCost {
			return costBrackets[i].markups[column], nil	
		}
	}
	return costBrackets[0].markups[column], nil
}
