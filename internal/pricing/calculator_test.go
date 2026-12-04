package pricing

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name           string
		cost, quantity int64
		want           Result
	}{
		{"exemplo da API", 1000, 300, Result{1900, 570000, 90}},
		{"quantidade intermediária", 1000, 250, Result{2000, 500000, 100}},
		{"quantidade mínima sem acréscimo", 500, 1, Result{500, 500, 0}},
		{"última quantidade sem acréscimo", 500, 49, Result{500, 24500, 0}},
		{"primeira quantidade com acréscimo", 500, 50, Result{1250, 62500, 150}},
		{"quantidade acima de 1000", 10000, 1001, Result{15000, 15015000, 50}},
		{"primeira faixa sem acréscimo", 199, 100, Result{199, 19900, 0}},
		{"segunda faixa sem acréscimo", 200, 50, Result{200, 10000, 0}},
		{"arredonda para baixo", 501, 300, Result{952, 285600, 90}},
		{"arredonda para cima", 502, 300, Result{954, 286200, 90}},
		{"meio centavo para cima antes do total", 501, 50, Result{1253, 62650, 150}},
		{"valor grande sem overflow intermediário", 95000000000000000, 50,
			Result{180500000000000000, 9025000000000000000, 90}},
		{"preço unitário no limite sem acréscimo", math.MaxInt64, 1,
			Result{math.MaxInt64, math.MaxInt64, 0}},
		{"total no limite", 1, math.MaxInt64, Result{1, math.MaxInt64, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.cost, tt.quantity)

			t.Logf("Teste: %v", tt.name)
			t.Logf("Custo: %v", tt.cost)
			t.Logf("Quantidade: %v", tt.quantity)
			t.Logf("Markup: %v", got.Markup)
			t.Logf("Custo unitário: %v", got.UnitPrice)
			t.Logf("Custo total: %v", got.TotalPrice)

			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if got != tt.want {
				t.Errorf("Calculate(%d, %d) = %+v; esperado %+v", tt.cost, tt.quantity, got, tt.want)
			}
		})
	}
}

func TestCalculateEntradasInvalidasEOverflow(t *testing.T) {
	tests := []struct {
		name           string
		cost, quantity int64
	}{
		{"custo zero", 0, 1},
		{"custo negativo", -1, 1},
		{"quantidade zero", 1000, 0},
		{"quantidade negativa", 1000, -1},
		{"overflow do preço unitário", math.MaxInt64, 50},
		{"overflow após arredondamento", 4854406335186724110, 50},
		{"overflow do total", 2, math.MaxInt64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.cost, tt.quantity)
			if err == nil {
				t.Fatalf("Calculate(%d, %d) deveria retornar erro", tt.cost, tt.quantity)
			}
			if got != (Result{}) {
				t.Errorf("resultado em caso de erro = %+v; esperado resultado vazio", got)
			}
		})
	}
}
