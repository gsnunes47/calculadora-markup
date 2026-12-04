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

	factor := 100 + markup
	// Separar quociente e resto evita overflow intermediário em cost * factor.
	whole := cost / 100
	fraction := (cost%100*factor + 50) / 100
	if whole > math.MaxInt64/factor {
		return Result{}, errors.New("o preço unitário excede o limite numérico")
	}
	unitPrice := whole * factor
	if unitPrice > math.MaxInt64-fraction {
		return Result{}, errors.New("o preço unitário excede o limite numérico")
	}
	unitPrice += fraction

	if quantity > math.MaxInt64/unitPrice {
		return Result{}, errors.New("o preço total excede o limite numérico")
	}
	return Result{
		UnitPrice:  unitPrice,
		TotalPrice: unitPrice * quantity,
		Markup:     markup,
	}, nil
}
