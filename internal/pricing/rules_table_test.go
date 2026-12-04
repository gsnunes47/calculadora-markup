package pricing

import (
	"fmt"
	"math"
	"testing"
)

func TestMarkupFaixas(t *testing.T) {
	// Expectativas independentes da tabela de produção.
	// A primeira faixa usa todos os percentuais zerados, conforme revisão.
	rows := []struct {
		min, max int64
		want     [6]int64
	}{
		{1, 199, [6]int64{0, 0, 0, 0, 0, 0}},
		{200, 499, [6]int64{0, 0, 150, 150, 120, 100}},
		{500, 999, [6]int64{0, 150, 100, 90, 80, 75}},
		{1000, 1499, [6]int64{0, 100, 100, 90, 80, 75}},
		{1500, 1999, [6]int64{0, 100, 90, 85, 75, 70}},
		{2000, 2999, [6]int64{0, 100, 90, 80, 70, 65}},
		{3000, 3999, [6]int64{0, 100, 80, 80, 70, 65}},
		{4000, 4999, [6]int64{0, 100, 75, 75, 70, 65}},
		{5000, 6999, [6]int64{0, 100, 75, 70, 65, 60}},
		{7000, math.MaxInt64, [6]int64{0, 90, 70, 65, 60, 50}},
	}
	quantities := []struct {
		value  int64
		column int
	}{
		{1, 0}, {2, 0}, {49, 0}, {50, 1}, {51, 1}, {99, 1},
		{100, 2}, {101, 2}, {250, 2}, {299, 2},
		{300, 3}, {301, 3}, {499, 3},
		{500, 4}, {501, 4}, {999, 4},
		{1000, 5}, {1001, 5}, {5000, 5}, {math.MaxInt64, 5},
	}

	for _, row := range rows {
		costs := []int64{row.min, row.max}
		if row.min == 7000 {
			costs = append(costs, 9999, 10000, 10001, 15000)
		}
		for _, cost := range costs {
			for _, quantity := range quantities {
				t.Run(fmt.Sprintf("custo_%d/quantidade_%d", cost, quantity.value), func(t *testing.T) {
					got, err := Markup(cost, quantity.value)
					if err != nil {
						t.Fatalf("erro inesperado: %v", err)
					}
					if want := row.want[quantity.column]; got != want {
						t.Errorf("Markup(%d, %d) = %d; esperado %d", cost, quantity.value, got, want)
					}
				})
			}
		}
	}
}

func TestMarkupEntradasInvalidas(t *testing.T) {
	tests := []struct {
		name           string
		cost, quantity int64
	}{
		{"custo zero", 0, 100},
		{"custo negativo", -1, 100},
		{"custo mínimo int64", math.MinInt64, 100},
		{"quantidade zero", 1000, 0},
		{"quantidade negativa", 1000, -1},
		{"quantidade mínima int64", 1000, math.MinInt64},
		{"ambos zero", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Markup(tt.cost, tt.quantity); err == nil {
				t.Errorf("Markup(%d, %d) deveria retornar erro", tt.cost, tt.quantity)
			}
		})
	}
}
