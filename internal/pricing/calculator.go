package pricing

import (
	"errors"
	"math"
)

// Result contém os preços em centavos e o percentual inteiro de acréscimo.
type Result struct {
	UnitPrice  int64
	TotalPrice int64
	Markup     int64
}

// Calculate arredonda o preço unitário para o centavo mais próximo antes de
// calcular o total. Empates de meio centavo são arredondados para cima.
func Calculate(cost, quantity int64) (Result, error) {
	markup, err := Markup(cost, quantity)
	if err != nil {
		return Result{}, err
	}

	return CalculateWithMarkup(cost, quantity, markup)
}

// CalculateWithMarkup aplica um percentual inteiro não negativo informado pelo
// usuário. A seleção automática da tabela continua sendo feita por Calculate.
func CalculateWithMarkup(cost, quantity, markup int64) (Result, error) {
	if cost <= 0 {
		return Result{}, errors.New("o custo unitário deve ser positivo")
	}
	if quantity <= 0 {
		return Result{}, errors.New("a quantidade deve ser positiva")
	}
	if markup < 0 {
		return Result{}, errors.New("o acréscimo deve ser um percentual inteiro não negativo")
	}

	// custo * markup / 100 é decomposto em produtos menores, preservando
	// centavos e evitando overflow intermediário mesmo para percentuais grandes.
	unitPrice := cost
	terms := [][2]int64{
		{cost / 100, markup},
		{cost % 100, markup / 100},
		{1, (cost%100*(markup%100) + 50) / 100},
	}
	for _, term := range terms {
		if term[0] != 0 && term[1] > (math.MaxInt64-unitPrice)/term[0] {
			return Result{}, errors.New("o preço unitário excede o limite numérico")
		}
		unitPrice += term[0] * term[1]
	}

	if quantity > math.MaxInt64/unitPrice {
		return Result{}, errors.New("o preço total excede o limite numérico")
	}
	return Result{
		UnitPrice:  unitPrice,
		TotalPrice: unitPrice * quantity,
		Markup:     markup,
	}, nil
}
